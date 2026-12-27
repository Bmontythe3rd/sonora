package storage

import (
	"fmt"
	"io"
	"io/fs"
	"net"
	"path"
	"strings"
	"time"

	"github.com/hirochachacha/go-smb2"
)

// SMBConfig describes a connection to an SMB2/3 NAS share (Synology, TrueNAS, Unraid, Windows, Samba).
type SMBConfig struct {
	Host     string
	Port     int
	Share    string
	Subpath  string
	Username string
	Password string
	Domain   string
}

// SMBEntry describes an audio or cover file discovered on an SMB share.
type SMBEntry struct {
	RelPath string // slash-separated path relative to share root (e.g. "Artist/Album/01.flac")
	Name    string
	Size    int64
	ModTime time.Time
}

// SMBSession wraps an active SMB2/3 connection and mounted share.
type SMBSession struct {
	conn  net.Conn
	sess  *smb2.Session
	share *smb2.Share
}

// DialSMB connects to an SMB2/3 NAS share completely in user-space (no root or OS mount needed).
func DialSMB(cfg SMBConfig) (*SMBSession, error) {
	host := strings.TrimSpace(cfg.Host)
	shareName := strings.Trim(strings.TrimSpace(cfg.Share), `/\`)
	if host == "" || shareName == "" {
		return nil, fmt.Errorf("NAS host and share name are required")
	}
	port := cfg.Port
	if port <= 0 {
		port = 445
	}

	addr := net.JoinHostPort(host, fmt.Sprintf("%d", port))
	conn, err := net.DialTimeout("tcp", addr, 10*time.Second)
	if err != nil {
		return nil, fmt.Errorf("connect to %s: %w", addr, err)
	}

	d := &smb2.Dialer{
		Initiator: &smb2.NTLMInitiator{
			User:     strings.TrimSpace(cfg.Username),
			Password: cfg.Password,
			Domain:   strings.TrimSpace(cfg.Domain),
		},
	}

	sess, err := d.Dial(conn)
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("SMB login failed: %w", err)
	}

	sh, err := sess.Mount(shareName)
	if err != nil {
		_ = sess.Logoff()
		_ = conn.Close()
		return nil, fmt.Errorf("mount share %q: %w", shareName, err)
	}

	return &SMBSession{conn: conn, sess: sess, share: sh}, nil
}

func (s *SMBSession) Close() {
	if s == nil {
		return
	}
	if s.share != nil {
		_ = s.share.Umount()
	}
	if s.sess != nil {
		_ = s.sess.Logoff()
	}
	if s.conn != nil {
		_ = s.conn.Close()
	}
}

func normalizeSMBPath(p string) string {
	p = strings.ReplaceAll(strings.TrimSpace(p), `\`, "/")
	p = strings.Trim(p, "/")
	if p == "" || p == "." {
		return "."
	}
	return p
}

// TestSMB verifies connectivity, authentication, share mount, and optional subpath access.
func TestSMB(cfg SMBConfig) (count int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("malformed SMB directory response: %v", r)
		}
	}()
	sess, err := DialSMB(cfg)
	if err != nil {
		return 0, err
	}
	defer sess.Close()

	base := normalizeSMBPath(cfg.Subpath)
	entries, err := sess.share.ReadDir(base)
	if err != nil {
		return 0, fmt.Errorf("read directory %q on share %q: %w", base, cfg.Share, err)
	}
	return len(entries), nil
}

// WalkFiles recursively enumerates files under subpath on the SMB share.
// Recovers safely from malformed SMB server ReadDir panics (defense-in-depth for GO-2026-5051).
func (s *SMBSession) WalkFiles(subpath string, fn func(entry SMBEntry) error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("malformed SMB directory response: %v", r)
		}
	}()
	start := normalizeSMBPath(subpath)
	return fs.WalkDir(s.share.DirFS("."), start, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		if d.IsDir() {
			if d.Name() != "." && strings.HasPrefix(d.Name(), ".") || strings.HasPrefix(d.Name(), "@") || d.Name() == "#recycle" {
				return fs.SkipDir
			}
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		return fn(SMBEntry{
			RelPath: strings.TrimPrefix(p, "./"),
			Name:    d.Name(),
			Size:    info.Size(),
			ModTime: info.ModTime(),
		})
	})
}

// OpenReadSeeker opens a file on the SMB share for streaming / HTTP Range serving.
func (s *SMBSession) OpenReadSeeker(relPath string) (*smb2.File, osFileInfo, error) {
	clean := normalizeSMBPath(relPath)
	f, err := s.share.Open(clean)
	if err != nil {
		return nil, osFileInfo{}, err
	}
	info, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return nil, osFileInfo{}, err
	}
	return f, osFileInfo{size: info.Size(), modTime: info.ModTime(), name: path.Base(clean)}, nil
}

type osFileInfo struct {
	size    int64
	modTime time.Time
	name    string
}

func (i osFileInfo) Size() int64        { return i.size }
func (i osFileInfo) ModTime() time.Time { return i.modTime }
func (i osFileInfo) Name() string       { return i.name }

// ReadFileBytes reads a small file (such as cover.jpg or .lrc lyrics) from the SMB share.
func (s *SMBSession) ReadFileBytes(relPath string, maxBytes int64) ([]byte, error) {
	f, err := s.share.Open(normalizeSMBPath(relPath))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, maxBytes))
}

// CopyToWriter copies an SMB file into a local writer (for ffprobe temp probing or mirror sync).
func (s *SMBSession) CopyToWriter(relPath string, dst io.Writer) error {
	f, err := s.share.Open(normalizeSMBPath(relPath))
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = io.Copy(dst, f)
	return err
}

// ReadDir lists directory entries at a given slash-separated SMB path (panic-guarded for GO-2026-5051).
func (s *SMBSession) ReadDir(dirPath string) (entries []fs.FileInfo, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("malformed SMB directory response: %v", r)
		}
	}()
	return s.share.ReadDir(normalizeSMBPath(dirPath))
}

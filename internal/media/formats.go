package media

import (
	"path/filepath"
	"strings"
)

// AudioFormats maps lowercase file extensions to MIME types.
// Every format FFmpeg/FFprobe can decode is supported.
var AudioFormats = map[string]string{
	".mp3":  "audio/mpeg",
	".flac": "audio/flac",
	".m4a":  "audio/mp4",
	".m4b":  "audio/mp4",
	".aac":  "audio/aac",
	".alac": "audio/mp4",
	".ogg":  "audio/ogg",
	".oga":  "audio/ogg",
	".opus": "audio/opus",
	".wav":  "audio/wav",
	".aiff": "audio/aiff",
	".aif":  "audio/aiff",
	".aifc": "audio/aiff",
	".wma":  "audio/x-ms-wma",
	".ape":  "audio/x-ape",
	".wv":   "audio/x-wavpack",
	".mpc":  "audio/x-musepack",
	".mp+":  "audio/x-musepack",
	".dsf":  "audio/x-dsf",
	".dff":  "audio/x-dff",
	".mka":  "audio/x-matroska",
	".weba": "audio/webm",
	".webm": "audio/webm",
	".ac3":  "audio/ac3",
	".dts":  "audio/vnd.dts",
	".amr":  "audio/amr",
	".caf":  "audio/x-caf",
	".spx":  "audio/ogg",
	".tta":  "audio/x-tta",
	".tak":  "audio/x-tak",
	".mp2":  "audio/mpeg",
	".mp1":  "audio/mpeg",
	".ra":   "audio/x-realaudio",
	".shn":  "audio/x-shorten",
	".ofr":  "audio/x-optimfrog",
	".mid":  "audio/midi",
}

// BrowserNativeFormats are containers/codecs modern browsers + ExoPlayer play natively without transcoding.
var BrowserNativeFormats = map[string]bool{
	"mp3":  true,
	"flac": true,
	"ogg":  true,
	"oga":  true,
	"opus": true,
	"wav":  true,
	"weba": true,
	"aac":  true,
}

func IsAudioFile(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	_, ok := AudioFormats[ext]
	return ok
}

func FormatFromPath(path string) string {
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(path), "."))
	return ext
}

func MimeForFormat(format string) string {
	f := strings.ToLower(strings.TrimPrefix(format, "."))
	if m, ok := AudioFormats["."+f]; ok {
		return m
	}
	return "application/octet-stream"
}

// CanDirectPlay determines whether a track's container + codec can be streamed directly
// to standard browsers/mobile players without transcoding.
func CanDirectPlay(format, codec string) bool {
	f := strings.ToLower(format)
	c := strings.ToLower(codec)
	if f == "m4a" || f == "m4b" {
		// M4A with AAC plays everywhere; M4A with ALAC needs transcoding on Chrome/Firefox/Android
		return c == "aac" || c == "mp3" || c == ""
	}
	if f == "ogg" || f == "oga" {
		return c == "vorbis" || c == "opus" || c == "flac" || c == ""
	}
	return BrowserNativeFormats[f]
}

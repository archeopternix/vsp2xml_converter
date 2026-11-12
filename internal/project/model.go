// Package project defines the shared in-memory and JSON representation used by
// parsers and exporters. It preserves decoded fields and selected raw data, not
// a lossless VSP copy; exporters do not need to interpret binary record offsets.
package project

import "fmt"

// Frame is an integer cut position or duration; seconds are derived at export.
type Frame int64

type Rational struct {
	Numerator   int64 `json:"numerator"`
	Denominator int64 `json:"denominator"`
}

type Source struct {
	Format     string `json:"format,omitempty"`
	Version    string `json:"version,omitempty"`
	FilePath   string `json:"filePath"`
	FileName   string `json:"fileName"`
	SizeBytes  int64  `json:"sizeBytes"`
	VSPVersion string `json:"vspVersion"`
}

type Project struct {
	DurationTicks    int64     `json:"durationTicks,omitempty"`
	PixelAspectRatio *Rational `json:"pixelAspectRatio,omitempty"`

	Name             string   `json:"name,omitempty"`
	FrameRate        Rational `json:"frameRate"`
	DurationFrames   Frame    `json:"durationFrames"`
	DurationTimecode string   `json:"durationTimecode,omitempty"`
	Width            int      `json:"width,omitempty"`
	Height           int      `json:"height,omitempty"`
}

// AudioInfo describes decoded PCM. BitRate remains nil unless a compressed source
// bitrate is known; the current parsers do not determine one or invoke ffprobe.
type AudioInfo struct {
	SampleRate    int    `json:"sampleRate"`
	Channels      int    `json:"channels"`
	BitsPerSample int    `json:"bitsPerSample"`
	PCMByteRate   int    `json:"pcmByteRate"`
	BlockAlign    int    `json:"blockAlign"`
	BitRate       *int64 `json:"bitRate"`
}

// VideoInfo describes stored source metadata, not the project's cut timebase.
type VideoInfo struct {
	PixelAspectRatio *Rational `json:"pixelAspectRatio,omitempty"`

	FrameRate  Rational `json:"frameRate"`
	Width      int      `json:"width"`
	Height     int      `json:"height"`
	FrameCount Frame    `json:"frameCount"`
}

type Media struct {
	DurationTicks     int64      `json:"durationTicks,omitempty"`
	StartTicks        int64      `json:"startTicks,omitempty"`
	ID                string     `json:"id"`
	OriginalPath      string     `json:"originalPath"`
	ResolvedPath      string     `json:"resolvedPath,omitempty"`
	OriginalName      string     `json:"originalName"`
	OriginalExtension string     `json:"originalExtension"`
	HasVideo          bool       `json:"hasVideo"`
	HasAudio          bool       `json:"hasAudio"`
	Audio             *AudioInfo `json:"audio,omitempty"`
	Video             *VideoInfo `json:"video,omitempty"`
	OriginalDuration  Frame      `json:"originalDurationFrames,omitempty"`
}

type Track struct {
	Muted bool   `json:"muted,omitempty"`
	Index int    `json:"index"`
	Name  string `json:"name"`
	Kind  string `json:"kind"`
}

// Frames describes clip timing in the project's frame timebase, with exclusive
// out points: SourceOut = SourceIn + Duration, TimelineOut = TimelineIn + Duration.
// Native source descriptor counts remain separate; unresolved timebases are not rescaled.
type Frames struct {
	Duration    Frame `json:"duration"`
	SourceIn    Frame `json:"sourceIn"`
	SourceOut   Frame `json:"sourceOut"`
	TimelineIn  Frame `json:"timelineIn"`
	TimelineOut Frame `json:"timelineOut"`
}

type Clip struct {
	Timing        *TickTiming `json:"timing,omitempty"`
	Muted         bool        `json:"muted,omitempty"`
	LinkedClipIDs []string    `json:"linkedClipIds,omitempty"`

	ID         string `json:"id"`
	MediaID    string `json:"mediaId"`
	Kind       string `json:"kind"`
	TrackIndex int    `json:"trackIndex"`
	TrackName  string `json:"trackName"`
	// DerivedFromClipID identifies generated camera audio, not a separate VSP record.
	DerivedFromClipID string `json:"derivedFromClipId,omitempty"`
	// AudioEnabled records audio state; nil means enabled for derived camera audio.
	// Frame-based FCPXML ignores this field and includes available video source audio.
	AudioEnabled       *bool          `json:"audioEnabled,omitempty"`
	AudioRole          string         `json:"audioRole,omitempty"`
	Frames             Frames         `json:"frames"`
	Confidence         string         `json:"confidence"`
	ParserRecordOffset int64          `json:"parserRecordOffset"`
	RawFields          map[string]any `json:"rawFields,omitempty"`
	Exported           *bool          `json:"exported,omitempty"`
	ExportNotes        []string       `json:"exportNotes,omitempty"`
}

// TickTiming preserves exact source and sequence positions in Document.TimeScale
// units per second. Frames remains a whole-frame approximation for these clips.
type TickTiming struct {
	SourceIn    int64 `json:"sourceIn"`
	SourceOut   int64 `json:"sourceOut"`
	TimelineIn  int64 `json:"timelineIn"`
	TimelineOut int64 `json:"timelineOut"`
}

type Diagnostic struct {
	Code     string `json:"code"`
	Message  string `json:"message"`
	Severity string `json:"severity"`
}

// Document is the schema 1.0 interchange boundary. Warnings and errors are top-level
// arrays; XML export adds per-clip export status to this model after encoding.
type Document struct {
	// TimeScale enables exact tick timing and explicit audio edits when nonzero.
	TimeScale     int64          `json:"timeScale,omitempty"`
	SchemaVersion string         `json:"schemaVersion"`
	Source        Source         `json:"source"`
	Project       Project        `json:"project"`
	Media         []Media        `json:"media"`
	Tracks        []Track        `json:"tracks"`
	Clips         []Clip         `json:"clips"`
	Raw           map[string]any `json:"raw,omitempty"`
	Warnings      []Diagnostic   `json:"warnings,omitempty"`
	Errors        []Diagnostic   `json:"errors,omitempty"`
}

// SeparateCameraAudio places derived audio tracks and clips beside their videos.
// It skips disabled source audio, existing derived clips and matching detached
// audio. Existing clip IDs survive; track indices and references are reordered.
func (doc *Document) SeparateCameraAudio() {
	media := make(map[string]Media, len(doc.Media))
	for _, m := range doc.Media {
		media[m.ID] = m
	}
	ids := make(map[string]bool, len(doc.Clips))
	derived := map[string]bool{}
	cameraTracks := map[int]Track{}
	maxTrack := 0
	for _, t := range doc.Tracks {
		maxTrack = max(maxTrack, t.Index)
	}
	for _, c := range doc.Clips {
		ids[c.ID] = true
		if c.DerivedFromClipID != "" {
			derived[c.DerivedFromClipID] = true
		}
	}
	for _, video := range doc.Clips {
		if video.Kind != "video" || !media[video.MediaID].HasAudio || derived[video.ID] || video.AudioEnabled != nil && !*video.AudioEnabled {
			continue
		}
		detached := false
		for _, c := range doc.Clips {
			if c.Kind == "audio" && c.DerivedFromClipID == "" && c.MediaID == video.MediaID && c.Frames.SourceIn == video.Frames.SourceIn && c.Frames.SourceOut == video.Frames.SourceOut {
				detached = true
				break
			}
		}
		if detached {
			continue
		}
		track, exists := cameraTracks[video.TrackIndex]
		if !exists {
			maxTrack++
			track = Track{Index: maxTrack, Name: video.TrackName + " Audio", Kind: "audio"}
			cameraTracks[video.TrackIndex] = track
			doc.Tracks = append(doc.Tracks, track)
		}
		id := video.ID + "-audio"
		for n := 2; ids[id]; n++ {
			id = fmt.Sprintf("%s-audio-%d", video.ID, n)
		}
		ids[id] = true
		doc.Clips = append(doc.Clips, Clip{
			ID: id, MediaID: video.MediaID, Kind: "audio", TrackIndex: track.Index, TrackName: track.Name,
			DerivedFromClipID: video.ID, AudioRole: "dialogue",
			Frames: video.Frames, Confidence: video.Confidence,
		})
	}
	videoTracks := map[string]int{}
	for _, c := range doc.Clips {
		if c.Kind == "video" {
			videoTracks[c.ID] = c.TrackIndex
		}
	}
	audioTracks := map[int]int{}
	audioClips := map[string][]Clip{}
	for _, c := range doc.Clips {
		if parentTrack := videoTracks[c.DerivedFromClipID]; parentTrack != 0 {
			audioTracks[c.TrackIndex] = parentTrack
			audioClips[c.DerivedFromClipID] = append(audioClips[c.DerivedFromClipID], c)
		}
	}
	if len(audioTracks) == 0 {
		return
	}
	orderedTracks := make([]Track, 0, len(doc.Tracks))
	for _, track := range doc.Tracks {
		if audioTracks[track.Index] != 0 {
			continue
		}
		orderedTracks = append(orderedTracks, track)
		for _, audioTrack := range doc.Tracks {
			if audioTracks[audioTrack.Index] == track.Index {
				orderedTracks = append(orderedTracks, audioTrack)
			}
		}
	}
	indices := make(map[int]int, len(orderedTracks))
	for i := range orderedTracks {
		indices[orderedTracks[i].Index] = i + 1
		orderedTracks[i].Index = i + 1
	}
	doc.Tracks = orderedTracks
	orderedClips := make([]Clip, 0, len(doc.Clips))
	for _, c := range doc.Clips {
		if videoTracks[c.DerivedFromClipID] != 0 {
			continue
		}
		orderedClips = append(orderedClips, c)
		orderedClips = append(orderedClips, audioClips[c.ID]...)
	}
	for i := range orderedClips {
		if index, exists := indices[orderedClips[i].TrackIndex]; exists {
			orderedClips[i].TrackIndex = index
		}
	}
	doc.Clips = orderedClips
}

package project

type Frame int64

type Rational struct {
	Numerator   int64 `json:"numerator"`
	Denominator int64 `json:"denominator"`
}

type Source struct {
	FilePath   string `json:"filePath"`
	FileName   string `json:"fileName"`
	SizeBytes  int64  `json:"sizeBytes"`
	VSPVersion string `json:"vspVersion"`
}

type Project struct {
	FrameRate        Rational `json:"frameRate"`
	DurationFrames   Frame    `json:"durationFrames"`
	DurationTimecode string   `json:"durationTimecode,omitempty"`
	Width            int      `json:"width,omitempty"`
	Height           int      `json:"height,omitempty"`
}

type Media struct {
	ID                string `json:"id"`
	OriginalPath      string `json:"originalPath"`
	ResolvedPath      string `json:"resolvedPath,omitempty"`
	OriginalName      string `json:"originalName"`
	OriginalExtension string `json:"originalExtension"`
	HasVideo          bool   `json:"hasVideo"`
	HasAudio          bool   `json:"hasAudio"`
	OriginalDuration  Frame  `json:"originalDurationFrames,omitempty"`
}

type Track struct {
	Index int    `json:"index"`
	Name  string `json:"name"`
	Kind  string `json:"kind"`
}

type Clip struct {
	ID                 string         `json:"id"`
	MediaID            string         `json:"mediaId"`
	Kind               string         `json:"kind"`
	TrackIndex         int            `json:"trackIndex"`
	TrackName          string         `json:"trackName"`
	SourceInFrames     Frame          `json:"sourceInFrames"`
	SourceOutFrames    Frame          `json:"sourceOutFrames"`
	DurationFrames     Frame          `json:"durationFrames"`
	TimelineInFrames   Frame          `json:"timelineInFrames"`
	TimelineOutFrames  Frame          `json:"timelineOutFrames"`
	Confidence         string         `json:"confidence"`
	ParserRecordOffset int64          `json:"parserRecordOffset"`
	RawFields          map[string]any `json:"rawFields,omitempty"`
	Exported           *bool          `json:"exported,omitempty"`
	ExportNotes        []string       `json:"exportNotes,omitempty"`
}

type Diagnostic struct {
	Code     string `json:"code"`
	Message  string `json:"message"`
	Severity string `json:"severity"`
}

type Document struct {
	SchemaVersion string       `json:"schemaVersion"`
	Source        Source       `json:"source"`
	Project       Project      `json:"project"`
	Media         []Media      `json:"media"`
	Tracks        []Track      `json:"tracks"`
	Clips         []Clip       `json:"clips"`
	Raw           map[string]any `json:"raw,omitempty"`
	Warnings      []Diagnostic `json:"warnings,omitempty"`
	Errors        []Diagnostic `json:"errors,omitempty"`
}

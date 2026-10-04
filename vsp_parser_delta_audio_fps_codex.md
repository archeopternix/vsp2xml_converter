# Delta für Codex – VSP Projekt-FPS, Projektname und Audio-Erkennung

## Ziel

Die bestehende VSP-Erkennung soll so angepasst werden, dass:

- die **Projekt-FPS** zuverlässig aus dem Projektkopf gelesen werden,
- Audio-Clips nicht aufgrund ihrer Audio-Frame-/Packet-Rate fälschlich als Video interpretiert werden,
- Samplingrate und Kanalzahl von Audio-Clips erkannt werden,
- die Quell-Bitrate nicht mit der dekodierten PCM-Rate verwechselt wird,
- der interne Projektname aus der VSP-Datei gelesen wird.

Analysierte Dateien:

```text
Test30p2.VSP
Test60p.VSP
AudioM4A.VSP
AudioMP3.VSP
```

---

## 1. Projekt-FPS

Die Projekt-FPS stehen im OLE-Stream:

```text
Contents
```

ab absolutem Offset:

```text
0x45
```

als Little-Endian `uint32` mit:

```text
FPS * 1000
```

Implementierung:

```go
rawFPS := binary.LittleEndian.Uint32(contents[0x45:0x49])
projectFPS := float64(rawFPS) / 1000.0
```

Ergebnisse:

```text
Test30p2.VSP  -> 29970 -> 29.970 fps
Test60p.VSP   -> 60104 -> 60.104 fps
AudioM4A.VSP  -> 29970 -> 29.970 fps
AudioMP3.VSP  -> 29970 -> 29.970 fps
```

Hinweis:

Die beiden Audio-Projekte wurden als ungefähr 29.997 fps beschrieben. In den VSP-Dateien selbst steht jedoch eindeutig:

```text
29970
```

also:

```text
29.970 fps
```

Die Frame-Duration bei `Contents + 0xACF` bestätigt dies:

```text
33367 us
1,000,000 / 33367 = 29.9697 fps
```

Für die Projekterkennung ist deshalb **29.970 fps** zu verwenden.

---

## 2. Auflösung

Direkt hinter dem Projekt-FPS-Feld stehen:

```text
0x49: uint16 Width
0x4B: uint16 Height
```

Bei allen hier relevanten FullHD-Projekten:

```text
1920 x 1080
```

---

## 3. Projektname

Der interne Projektname soll **nicht** aus dem Dateinamen des geöffneten Files abgeleitet werden.

Im `Contents`-Stream steht gegen Ende ein vollständiger Windows-Pfad auf `.VSP`.

Beispiele:

```text
Z:\AudioM4A\AudioM4A.VSP
Z:\AudioMP4\AudioMP4.VSP
```

Daraus:

```text
AudioM4A.VSP
AudioMP4.VSP
```

Wichtig:

Die hochgeladene Datei:

```text
AudioMP3.VSP
```

enthält intern:

```text
Z:\AudioMP4\AudioMP4.VSP
```

Der tatsächliche in der Projektdatei gespeicherte Projektname ist daher:

```text
AudioMP4.VSP
```

Implementierung:

1. Im `Contents`-Stream nach ASCII-Windows-Pfaden suchen, die auf `.VSP` enden.
2. Den internen Projektpfad verwenden.
3. Mit `filepath.Base()` den Projektnamen bestimmen.
4. Nicht den Namen der hochgeladenen Datei als Projektname verwenden, falls ein interner `.VSP`-Pfad gefunden wurde.

---

# 4. Externe Media-Source-Records

Die untersuchten VSP-Dateien speichern Quellmedien als **1-Byte-length-prefixed ASCII Windows path**.

Schema:

```text
uint8 pathLength
byte[pathLength] path
binary media metadata ...
```

Beispiele:

```text
AudioM4A:
pathLength = 50
Z:\AudioM4A\10 Years - Wasteland (128kbit_AAC).m4a

AudioMP3:
pathLength = 61
Z:\AudioMP4\3 Doors Down - Behind Those Eyes (64kbit_MP3).mp3
```

Auch die Video-Testprojekte verwenden dieselbe Form:

```text
Z:\Test30p2\IMGA0661.MP4
Z:\Test60p\VID_20211031_143656.mp4
```

Deshalb keine absoluten Offsets wie `0x17AC` für Media-Clips hardcoden.

Stattdessen Media-Source-Records anhand dieses Schemas erkennen.

Beispielalgorithmus:

```go
for pos := 0; pos < len(contents); pos++ {
    n := int(contents[pos])

    if n < 3 || pos+1+n > len(contents) {
        continue
    }

    candidate := string(contents[pos+1 : pos+1+n])

    if looksLikeWindowsMediaPath(candidate) {
        // media source record found
    }
}
```

Der Projektpfad am Ende des Files folgt nicht zwingend demselben Media-Record-Schema und muss separat erkannt werden.

---

# 5. Audio-Record: relative Struktur

Für die beiden Audio-Testdateien ist die Audio-Konfiguration relativ zum Ende des Source-Pfads identifizierbar.

Definiere:

```go
pathEnd := recordOffset + 1 + pathLength
```

Dann:

```text
pathEnd + 0x1E : uint16 channel count
pathEnd + 0x20 : uint32 sample rate
pathEnd + 0x24 : uint32 decoded PCM bytes per second
pathEnd + 0x28 : uint16 block align
pathEnd + 0x2A : uint16 bits per sample
```

## AudioM4A.VSP

```text
channels             = 2
sample rate          = 44100 Hz
PCM bytes/sec        = 176400
block align          = 4
bits/sample          = 16
```

Prüfung:

```text
44100 samples/sec
* 2 channels
* 2 bytes/sample
= 176400 bytes/sec
```

## AudioMP3.VSP

```text
channels             = 2
sample rate          = 22050 Hz
PCM bytes/sec        = 88200
block align          = 4
bits/sample          = 16
```

Prüfung:

```text
22050 samples/sec
* 2 channels
* 2 bytes/sample
= 88200 bytes/sec
```

---

# 6. Audio-Erkennung

Audio-Clips sollen vor jeder FPS-Auswertung als Audio klassifiziert werden.

Für die erste Implementierung:

```go
type MediaKind int

const (
    MediaUnknown MediaKind = iota
    MediaVideo
    MediaAudio
)
```

Audio-Erkennung anhand von:

1. Audio-Dateiendung, und
2. plausibler Audio-Struktur hinter dem Source-Pfad.

Bekannte Audio-Endungen mindestens:

```text
.mp3
.m4a
.aac
.wav
.wma
.flac
.ogg
.opus
```

Plausibilitätsprüfung:

```go
channels := binary.LittleEndian.Uint16(contents[pathEnd+0x1E:])
sampleRate := binary.LittleEndian.Uint32(contents[pathEnd+0x20:])
byteRate := binary.LittleEndian.Uint32(contents[pathEnd+0x24:])
blockAlign := binary.LittleEndian.Uint16(contents[pathEnd+0x28:])
bitsPerSample := binary.LittleEndian.Uint16(contents[pathEnd+0x2A:])
```

Beispielsweise:

```go
validAudio :=
    channels >= 1 &&
    channels <= 8 &&
    sampleRate >= 8000 &&
    sampleRate <= 384000 &&
    blockAlign > 0 &&
    bitsPerSample > 0
```

Nur wenn die Struktur plausibel ist, die Werte übernehmen.

---

# 7. Kritische Korrektur: Audio-FPS sind keine Video-FPS

Die beobachteten Werte:

```text
MP3: 38.281 fps
M4A: 43.066 fps
```

sind keine Projekt- oder Video-Frameraten.

Sie ergeben sich aus der Audio-Frame-/Packet-Struktur.

## MP3

Samplingrate:

```text
22050 Hz
```

Bei MPEG-2 Layer III werden 576 Samples pro Audio-Frame verwendet:

```text
22050 / 576
= 38.28125 audio frames/sec
```

## AAC / M4A

Samplingrate:

```text
44100 Hz
```

AAC verwendet typischerweise 1024 Samples pro Audio-Frame:

```text
44100 / 1024
= 43.06640625 audio frames/sec
```

Diese Werte dürfen niemals in:

```go
VideoFPS
ProjectFPS
FPS
```

gespeichert werden.

Wenn sie überhaupt benötigt werden, separates Feld verwenden:

```go
AudioFrameRate float64
```

oder:

```go
AudioPacketRate float64
```

Die Projekt-FPS bleiben unabhängig davon:

```text
29.970 fps
```

---

# 8. Reihenfolge der Erkennung korrigieren

Falsch:

```text
Media record
  -> irgendeine Rate finden
  -> als FPS interpretieren
  -> Video annehmen
```

Richtig:

```text
Media source path
  ↓
Media-Typ bestimmen
  ↓
AUDIO?
  ├─ ja -> Audio-Metadaten lesen
  │        sample rate
  │        channels
  │        bits/sample
  │        KEINE Video-FPS ableiten
  │
  └─ nein -> Video-Metadaten / Video-FPS auswerten
```

Projekt-FPS werden ausschließlich aus dem Projektkopf gelesen:

```text
Contents + 0x45
```

und sind unabhängig von einzelnen Clips.

---

# 9. Bitrate: nicht aus dem PCM-Feld lesen

Der Wert bei:

```text
pathEnd + 0x24
```

ist **nicht die komprimierte Quell-Bitrate**.

Beispiele:

```text
M4A:
176400 bytes/sec
= 1411.2 kbit/sec

MP3:
88200 bytes/sec
= 705.6 kbit/sec
```

Diese Werte entsprechen der intern beschriebenen dekodierten PCM-Darstellung:

```text
sampleRate * channels * bytesPerSample
```

Sie dürfen deshalb nicht als:

```text
126 kbit/s
64 kbit/s
```

ausgegeben werden.

---

# 10. Komprimierte Audio-Bitrate

In den beiden analysierten VSP-Dateien konnte **kein verlässlich zuordenbares Feld für die tatsächliche komprimierte Quell-Bitrate** identifiziert werden.

Insbesondere:

```text
AudioM4A actual bitrate: ca. 126 kbit/s
```

aber der Dateiname enthält:

```text
(128kbit_AAC)
```

Damit ist bereits bewiesen:

> Die Bitrate darf nicht aus dem Dateinamen abgeleitet werden.

Ebenso dürfen allgemeine Werte wie `64000`, `128000` oder die PCM-Byte-Rate nicht ohne strukturelle Zuordnung als Source-Bitrate interpretiert werden.

Empfohlene Implementierung:

```go
type AudioInfo struct {
    Codec         string
    SampleRate    int
    Channels      int
    BitsPerSample int

    BitRate *int64
}
```

Regel:

```text
Wenn Quelldatei verfügbar:
    ffprobe verwenden und echte BitRate lesen.

Wenn Quelldatei nicht verfügbar:
    BitRate = nil / unknown.
```

Keine Bitrate raten.

---

# 11. Codec / Container

Für die beiden Testdateien kann der Source-Typ zuverlässig aus der Dateiendung abgeleitet werden:

```text
.m4a -> M4A container / AAC audio expected
.mp3 -> MP3
```

Für eine robuste Implementierung:

```text
1. Dateiendung als Hint verwenden.
2. Wenn Quelldatei vorhanden ist, ffprobe als authoritative source verwenden.
3. VSP-internen numerischen Feldern keinen Codec-Namen zuweisen, solange deren Semantik nicht durch weitere Testdateien bestätigt ist.
```

Insbesondere die kleinen internen Werte unmittelbar vor der Audio-Struktur unterscheiden sich zwischen MP3 und M4A, wurden aber anhand von nur zwei Dateien noch nicht ausreichend abgesichert und sollen daher nicht als feste Codec-IDs implementiert werden.

---

# 12. Audio-Spuren / Tracknamen

Die Strings:

```text
Sprache
Musik1
Musik2
...
Musik8
```

sind in beiden Projekten vorhanden.

Sie stellen die in VideoStudio vorhandenen Trackdefinitionen dar und **nicht automatisch belegte Audiospuren**.

Deshalb:

```text
NICHT:
Anzahl "MusikX"-Strings == Anzahl Audiospuren
```

Beide Testprojekte enthalten genau ein tatsächliches Audio-Medium.

Für die Erkennung belegter Audio-Tracks muss später die Timeline-Zuordnung der Media-Items ausgewertet werden.

Für die aktuelle Audio-Media-Erkennung genügt:

```text
ein erkannter externer Audio-Source-Record
```

nicht als allgemeine Aussage über die Anzahl aller konfigurierten Projekttracks.

---

# 13. Erwartete Ergebnisse der vier Testprojekte

## Test30p2.VSP

```text
ProjectFPS:   29.970
Resolution:   1920x1080
ProjectName:  Test30p2.VSP
```

## Test60p.VSP

```text
ProjectFPS:   60.104
Resolution:   1920x1080
ProjectName:  Test60p.VSP
```

## AudioM4A.VSP

```text
ProjectFPS:       29.970
ProjectName:      AudioM4A.VSP

MediaKind:        Audio
SourceExtension:  .m4a
Channels:         2
SampleRate:       44100
BitsPerSample:    16

PCMByteRate:      176400
SourceBitRate:    unknown from VSP

AudioPacketRate:
44100 / 1024 = 43.0664 frames/sec

This value MUST NOT overwrite ProjectFPS or VideoFPS.
```

## AudioMP3.VSP

Hinweis: interner Projektname weicht vom hochgeladenen Dateinamen ab.

```text
ProjectFPS:       29.970
ProjectName:      AudioMP4.VSP

MediaKind:        Audio
SourceExtension:  .mp3
Channels:         2
SampleRate:       22050
BitsPerSample:    16

PCMByteRate:      88200
SourceBitRate:    unknown from VSP

AudioPacketRate:
22050 / 576 = 38.28125 frames/sec

This value MUST NOT overwrite ProjectFPS or VideoFPS.
```

---

# 14. Empfohlene Datenmodelle

```go
type ProjectInfo struct {
    Name string

    FPS float64

    Width  int
    Height int

    Media []MediaItem
}
```

```go
type MediaItem struct {
    Path string

    Kind MediaKind

    Video *VideoInfo
    Audio *AudioInfo
}
```

```go
type VideoInfo struct {
    FPS float64

    Width  int
    Height int
}
```

```go
type AudioInfo struct {
    Codec string

    SampleRate int
    Channels   int

    BitsPerSample int
    PCMByteRate   int

    BitRate *int64

    AudioFrameRate *float64
}
```

Wichtig:

```text
ProjectInfo.FPS
VideoInfo.FPS
AudioInfo.AudioFrameRate
```

sind drei semantisch unterschiedliche Werte und dürfen nicht vermischt werden.

---

# 15. Konkrete Delta-Anweisung für Codex

## A. Projekt-FPS

Projekt-FPS ausschließlich aus:

```text
Contents[0x45:0x49]
```

als Little-Endian `uint32 / 1000`.

Keine Clip-Raten zur Bestimmung der Projekt-FPS verwenden.

## B. Media Source Records

Length-prefixed Windows-Pfade erkennen:

```text
uint8 length
ASCII path[length]
```

Pfadendung bestimmen.

## C. Audio erkennen

Bei Audio-Endungen:

```text
.mp3 .m4a .aac .wav .wma .flac .ogg .opus
```

Audio-Descriptor relativ zu `pathEnd` lesen:

```text
+0x1E channels
+0x20 sampleRate
+0x24 PCMByteRate
+0x28 blockAlign
+0x2A bitsPerSample
```

Werte plausibilisieren.

## D. Audio-FPS nicht als Video-FPS verwenden

Werte um:

```text
38.281
43.066
```

bei Audio-Material niemals auf `VideoFPS` oder `ProjectFPS` schreiben.

## E. Bitrate

`PCMByteRate` nicht als Source-Bitrate interpretieren.

Echte komprimierte Bitrate:

```text
ffprobe(source file)
```

Falls Source nicht verfügbar:

```text
unknown / nil
```

## F. Projektname

Internen `.VSP`-Pfad im `Contents`-Stream suchen und dessen Basename verwenden.

Nicht den Upload-Dateinamen bevorzugen.

## G. Track-Zählung

Strings wie:

```text
Sprache
Musik1...Musik8
```

nicht als belegte Trackanzahl zählen.

Sie sind Trackdefinitionen.

---

# 16. Tests ergänzen

Mindestens:

```go
func TestProjectFPS30p(t *testing.T)
func TestProjectFPS60p(t *testing.T)

func TestM4AAudioDetection(t *testing.T)
func TestMP3AudioDetection(t *testing.T)

func TestAudioFrameRateIsNotVideoFPS(t *testing.T)

func TestM4ASampleRate44100(t *testing.T)
func TestMP3SampleRate22050(t *testing.T)

func TestPCMByteRateIsNotCompressedBitrate(t *testing.T)

func TestInternalProjectNameOverridesUploadedFilename(t *testing.T)
```

Erwartung für den letzten Test:

```text
input filename:
AudioMP3.VSP

internal project path:
Z:\AudioMP4\AudioMP4.VSP

result:
ProjectName == "AudioMP4.VSP"
```

---

# 17. Wichtigste Regel

Die zentrale Korrektur lautet:

```text
Project FPS
    != Video Clip FPS
    != Audio Frame / Packet Rate
```

und insbesondere:

```text
38.281 fps MP3
43.066 fps AAC
```

sind Audio-Frame-Raten und dürfen nicht zur Video- oder Projekt-FPS-Erkennung verwendet werden.

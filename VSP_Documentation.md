# Corel VideoStudio VSP – Formatspezifikation für Schnittdaten

Stand: 4. Oktober 2026.

## 1. Geltungsbereich und Nachweisstand

Diese Spezifikation beschreibt die bislang identifizierten binären Strukturen der vorliegenden Corel-VideoStudio-Projektdateien. Der Fokus liegt auf Projekt-Zeitbasis, Medienquellen, Spurzuordnung, Quellbereichen und Positionen auf der Timeline. Transitions und Filter liegen außerhalb des Geltungsbereichs. Ihre Records und Parameter werden hier nicht spezifiziert.

Es handelt sich um eine partielle Reverse-Engineering-Spezifikation. Die beschriebenen VSP-Felder sind für die genannten Belegdateien nachgewiesen; ihre unveränderte Verwendung in anderen Versionen und Projektkonstellationen ist damit nicht belegt. Unbekannte Bytes sind nicht automatisch Padding oder reservierte Felder.

Die Kennzeichnungen gelten jeweils für die konkrete Aussage über Position, Darstellung oder Bedeutung:

| Status | Bedeutung |
|---|---|
| CONFIRMED | In den angegebenen Belegdateien direkt beobachtet oder durch kontrollierte Schnittvarianten belegt. |
| STRONGLY INFERRED | Interpretation passt zu den Beobachtungen; alternative Bedeutungen sind noch nicht ausgeschlossen. |
| UNKNOWN / OPEN | Feldbreite, Bedeutung, Verknüpfung oder Gültigkeit noch nicht bestimmt. |
| STANDARD | Bestandteil des Microsoft-Containerformats MS-CFB, unabhängig von der VSP-Nutzlast. |

Die bestehende Strukturbeschreibung wurde mit dem aktuellen Quellcode abgeglichen und die acht verfügbaren Dateien binär eingesehen. Eine im Quellcode verwendete Interpretation allein begründet keinen Status CONFIRMED. APIs, Datenmodelle des Konverters, Eingabeprüfungen und Exportverfahren sind nicht Bestandteil dieser Formatspezifikation.

### 1.1 Belegdateien

Alle acht Dateien enthalten die ASCII-Kennung `V25.00`, einen CFB-Container der Version 3 und einen Stream `Contents`. Die Auflösung beträgt jeweils 1920 × 1080.

| Datei | Contents-Länge in Bytes | FPS-Rohwert | Projekt-FPS | Gespeicherter interner Projektname |
|---|---:|---:|---:|---|
| `Test1.VSP` | 11960 | 59940 | 59,940 | `Test1.VSP` |
| `Test2.VSP` | 11960 | 59940 | 59,940 | `Test2.VSP` |
| `Test3.VSP` | 11960 | 59940 | 59,940 | `Test3.VSP` |
| `Test4.VSP` | 12603 | 59940 | 59,940 | `Test4.VSP` |
| `Test30p2.VSP` | 11944 | 29970 | 29,970 | `Test30p2.VSP` |
| `Test60p.VSP` | 11954 | 60104 | 60,104 | `Test60p.VSP` |
| `AudioM4A.VSP` | 11371 | 29970 | 29,970 | `AudioM4A.VSP` |
| `AudioMP3.VSP` | 11382 | 29970 | 29,970 | `AudioMP4.VSP` |

Die Dateien befinden sich im Verzeichnis `test/`. Ihre Namen sind Belegbezeichnungen und keine Formatkennungen.

## 2. Zahlen, Adressen und Begriffe

Alle Offsets sind hexadezimale Byteadressen ab Null. Mehrbytewerte der hier beschriebenen Strukturen sind Little-Endian (LE).

| Symbol / Typ | Definition |
|---|---|
| `file + x` | Adresse relativ zum Anfang der vollständigen VSP-Datei. Nur für Containerfelder verwendet. |
| `Contents + x` | Adresse relativ zum Anfang des logischen Streams `Contents`. |
| `entry + x` | Adresse relativ zum Anfang eines CFB-Verzeichniseintrags. |
| `P` | Contents-Adresse des Längenbytes eines Medienpfads. |
| `L` | Im Längenbyte gespeicherte Anzahl Pfadbytes. |
| `E = P + 1 + L` | Adresse unmittelbar nach dem letzten Pfadbyte. |
| `R` | Bezugsadresse des in Kapitel 7 beschriebenen Audio-Timeline-Records. |
| `uint8` / `uint16 LE` / `uint32 LE` / `uint64 LE` | Vorzeichenlose Zahl mit 1 / 2 / 4 / 8 Bytes. |
| `uint24 LE` | Wert aus drei Bytes: `b0 + 256*b1 + 65536*b2`. Bei Timing-Feldern ist die tatsächliche Speicherbreite noch offen. |
| Frame | Diskrete Position beziehungsweise Länge; die Zuordnung zur jeweiligen Zeitbasis wird pro Feld beschrieben. |

Eine Medienquelle bezeichnet eine referenzierte Datei. Ein Clip bezeichnet eine Verwendung eines Quellbereichs auf der Timeline. Mehrere Quellenpfad-Vorkommen können dieselbe Datei betreffen. Weder die Zahl der Pfadvorkommen noch die Zahl der Tracknamen bestimmt die Anzahl der Clips oder belegten Spuren.

## 3. OLE/CFB-Container

### 3.1 Header und Sektoren

Die VSP-Dateien verwenden Microsoft Compound File Binary Format. Die folgenden Containerfelder sind STANDARD; die acht Belegdateien verwenden 512-Byte-Sektoren. Der 512-Byte-Header beginnt bei Dateiadresse Null. Die CFB-Version ist unabhängig von der VSP-Kennung `V25.00`.

| Dateioffset | Bytes | Darstellung | Bedeutung |
|---:|---:|---|---|
| `0x00` | 8 | Bytefolge | Signatur `D0 CF 11 E0 A1 B1 1A E1` |
| `0x18` | 2 | uint16 LE | Minor Version; beobachtet `0x003E` |
| `0x1A` | 2 | uint16 LE | Major Version; beobachtet `3` |
| `0x1C` | 2 | uint16 LE | Byte Order; `0xFFFE` |
| `0x1E` | 2 | uint16 LE | Sector Shift; beobachtet `9`, Sektorgröße `2^9 = 512` Bytes |
| `0x20` | 2 | uint16 LE | Mini Sector Shift; beobachtet `6`, Minisektorgröße 64 Bytes |
| `0x28` | 4 | uint32 LE | Anzahl Verzeichnissektoren; bei CFB-Version 3 null |
| `0x2C` | 4 | uint32 LE | Anzahl FAT-Sektoren |
| `0x30` | 4 | uint32 LE | Erster Verzeichnissektor |
| `0x38` | 4 | uint32 LE | Mini-Stream-Grenze; standardmäßig 4096 Bytes |
| `0x3C` | 4 | uint32 LE | Erster MiniFAT-Sektor |
| `0x40` | 4 | uint32 LE | Anzahl MiniFAT-Sektoren |
| `0x44` | 4 | uint32 LE | Erster zusätzlicher DIFAT-Sektor |
| `0x48` | 4 | uint32 LE | Anzahl zusätzlicher DIFAT-Sektoren |
| `0x4C` | 436 | 109 × uint32 LE | DIFAT-Einträge im Header; Adressen von FAT-Sektoren |

Andere Headerfelder behalten ihre Bedeutung nach [MS-CFB, Compound File Header](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-cfb/05060311-bfce-4b12-874d-71fd4ce63aea). Die Tabelle definiert keine VSP-spezifischen Erweiterungen des Containerheaders.

### 3.2 FAT, DIFAT und Streamketten

Die DIFAT benennt FAT-Sektoren. Die FAT enthält je Sektor einen 4-Byte-Eintrag mit der Nummer des nächsten Sektors oder einer Sonderkennung. Eine Streamkette beschreibt die logische Reihenfolge ihrer Sektoren; physische Zusammenhängigkeit ist nicht vorausgesetzt.

Für einen regulären Sektor mit Nummer `n` gilt:

```text
Dateiadresse = (n + 1) × Sektorgröße
```

| FAT-Wert | Bedeutung |
|---|---|
| `0xFFFFFFFE` | ENDOFCHAIN; Ende einer Kette |
| `0xFFFFFFFF` | FREESECT; freier Sektor |
| `0xFFFFFFFD` | FATSECT; FAT-Sektor |
| `0xFFFFFFFC` | DIFSECT; DIFAT-Sektor |

MiniFAT und Mini-Stream dienen der Speicherung kleiner Streams. Sämtliche vorliegenden `Contents`-Streams überschreiten 4096 Bytes und liegen in regulären FAT-Ketten. Daraus folgt keine Beschränkung anderer VSP-Dateien auf diese Speicherform. Die Standardstruktur ist in [MS-CFB, FAT Sectors](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-cfb/30e1013a-a0ff-4404-9ccf-d75d835ff404) definiert.

### 3.3 Verzeichniseinträge und Contents

CFB-Verzeichniseinträge sind jeweils 128 Bytes groß. Die folgende Auswahl beschreibt die für die Identifikation und Lage eines Streams relevanten STANDARD-Felder.

| Offset zu entry | Bytes | Darstellung | Bedeutung |
|---:|---:|---|---|
| `0x00` | 64 | UTF-16LE | Name einschließlich Nullabschluss |
| `0x40` | 2 | uint16 LE | Namenslänge in Bytes einschließlich Nullabschluss |
| `0x42` | 1 | uint8 | Objekttyp; `2` = Stream, `5` = Root Storage |
| `0x44` | 4 | uint32 LE | Linker Geschwistereintrag |
| `0x48` | 4 | uint32 LE | Rechter Geschwistereintrag |
| `0x4C` | 4 | uint32 LE | Kind-Eintrag |
| `0x74` | 4 | uint32 LE | Erster Sektor |
| `0x78` | 8 | uint64 LE | Streamlänge; bei CFB-Version 3 sind die oberen 32 Bits null |

Der Containerstandard beschreibt die vollständige Struktur einschließlich Objektbaum und Metadaten: [MS-CFB, Directory Entry](https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-cfb/60fe8611-66c3-496b-b70d-a504c94c9ace).

In allen acht Belegdateien sind `Root Entry` und der Stream `Contents` vorhanden. Die fachliche VSP-Nutzlast liegt in `Contents`. Die Adressen der folgenden Kapitel beziehen sich auf dessen logische Bytes, nicht auf CFB-Sektorpositionen oder Dateiadressen. Zusätzliche VSP-Streams und deren Bedeutung sind durch diese Dateien nicht belegt.

## 4. Projektkopf

### 4.1 Feldübersicht

| Contents-Offset | Bytes | Darstellung | Bedeutung | Nachweis |
|---:|---:|---|---|---|
| `0x00` | 1 | uint8 | Beobachtet `6`; wahrscheinlich Länge der folgenden Versionskennung | Wert CONFIRMED, Längenbedeutung STRONGLY INFERRED; alle acht Dateien |
| `0x01` | 6 | ASCII | Kennung `V25.00` | Lage und Text CONFIRMED; alle acht Dateien |
| `0x07` | 2 | Bytefolge | Beobachtet `00 00`; Bedeutung offen | UNKNOWN / OPEN; alle acht Dateien |
| `0x09` | 1 | uint8 | Beobachtet `11`; wahrscheinlich Länge des folgenden Zeittexts | Wert CONFIRMED, Längenbedeutung STRONGLY INFERRED; alle acht Dateien |
| `0x0A` | 11 | ASCII | Projektbezogener Zeittext, siehe 4.3 | Text und Lage CONFIRMED; genaue Semantik teilweise offen |
| `0x45` | 4 | uint32 LE | Projekt-Framerate × 1000 | CONFIRMED; alle acht Dateien |
| `0x49` | 2 | uint16 LE | Projektbreite in Pixeln | CONFIRMED im vorhandenen 1920×1080-Korpus; andere Auflösungen offen |
| `0x4B` | 2 | uint16 LE | Projekthöhe in Pixeln | CONFIRMED im vorhandenen 1920×1080-Korpus; andere Auflösungen offen |

Ob `V25.00` eine reine Dateiformatversion, eine Produktversion oder eine kombinierte Kennung bezeichnet, ist UNKNOWN / OPEN. Andere Kennungswerte sind bislang nicht durch Belegdateien vertreten. Die unbeschriebenen Bereiche zwischen den Kopffeldern besitzen noch keine gesicherte Felddefinition.

### 4.2 Projekt-Framerate und Frame-Dauer

Die Projekt-Framerate ergibt sich exakt aus dem gespeicherten Wert:

```text
Projekt-FPS = rawFPS / 1000
```

`29970` bezeichnet 29,970 fps, `59940` bezeichnet 59,940 fps und `60104` bezeichnet 60,104 fps. Eine Umdeutung zu `30000/1001` oder `60000/1001` ist nicht im Feld enthalten. Projekt-FPS, Videoquell-FPS, Audio-Paketrate und Audio-Samplingrate sind voneinander unabhängige Größen.

Bei `Contents + 0xACF` liegen folgende vier Bytes, als uint32 LE dargestellt:

| Belegdateien | Rohwert | Interpretation als Frame-Dauer | Reziproker Wert |
|---|---:|---|---:|
| `Test1`–`Test4` | 16683 | Mikrosekunden pro Frame | ca. 59,9413 fps |
| `Test30p2`, `AudioM4A`, `AudioMP3` | 33367 | Mikrosekunden pro Frame | ca. 29,9697 fps |
| `Test60p` | 16638 | Mikrosekunden pro Frame | ca. 60,1034 fps |

Die Lage und Rohwerte sind CONFIRMED. Die Interpretation als gerundete Frame-Dauer ist STRONGLY INFERRED. Die universelle Record-Zugehörigkeit und Feldbreite sind offen; die oberen zwei Bytes sind in allen vorhandenen Beispielen null. Dieses Feld ist kein zweites gesichertes Projekt-FPS-Feld.

### 4.3 Zeittext und nominelle Framezählung

Der Zeittext bei `Contents + 0x0A` hat in den Belegdateien zwei Schreibweisen:

```text
HH:MM:SS:FF
HH:MM:SS.FF
```

| Datei | Gespeicherter Text | Nominelle Zählbasis | Daraus abgeleitete Framezahl |
|---|---|---:|---:|
| `Test1.VSP` | `00:00:18:31` | 60 | 1111 |
| `Test2.VSP` | `00:00:07:53` | 60 | 473 |
| `Test3.VSP`, `Test4.VSP` | `00:00:05:00` | 60 | 300 |
| `Test30p2.VSP` | `00:00:03.00` | 30 | 90 |
| `Test60p.VSP` | `00:00:06:29` | 60 | 389 |
| `AudioM4A.VSP` | `00:00:05.00` | 30 | 150 |
| `AudioMP3.VSP` | `00:00:05.01` | 30 | 151 |

Bei nomineller Basis `N` lautet die Interpretation:

```text
Frames = ((HH × 60 + MM) × 60 + SS) × N + FF
```

Die Zählbasen 30 und 60 und die Deutung von `FF` als Frameanteil sind STRONGLY INFERRED aus der Übereinstimmung mit den Schnittwerten. Der Punkt allein belegt keine Dezimalsekunden. Welche Projekteigenschaft die Wahl des Trennzeichens bestimmt, ist UNKNOWN / OPEN. Ein Drop-Frame-Merkmal ist bislang nicht identifiziert.

Bei `Test60p.VSP` ergeben sich 389 nominelle Frames, während der Video-Schnittbereich eine Länge von 209 Frames enthält. Beide Rohwerte sind vorhanden. Ob der Zeittext etwa die Projektlänge, einen anderen Bereich oder einen gespeicherten früheren Zustand bezeichnet, ist offen. Das Feld ist deshalb nicht universell als Clip-Dauer spezifiziert.

### 4.4 Interner Projektpfad

Ein ASCII-Windows-Pfad zur Projektdatei liegt im hinteren Teil von `Contents`. Seine Position und Länge variieren. Die Zeichenfolge endet auf `.VSP`; in den acht Belegdateien folgt ein Nullbyte. Die vollständige Einbettung in einen übergeordneten Record ist UNKNOWN / OPEN.

| Datei | Contents-Adresse des ersten Pfadbytes | Gespeicherter Pfad |
|---|---:|---|
| `Test1.VSP` | `0x2B72` | `Z:\Test1.VSP` |
| `Test2.VSP` | `0x2B72` | `Z:\Test2.VSP` |
| `Test3.VSP` | `0x2B72` | `Z:\Test3.VSP` |
| `Test4.VSP` | `0x2DF5` | `Z:\Test4.VSP` |
| `Test30p2.VSP` | `0x2B62` | `Z:\Test30p2\Test30p2.VSP` |
| `Test60p.VSP` | `0x2B6C` | `Z:\Test60p\Test60p.VSP` |
| `AudioM4A.VSP` | `0x2925` | `Z:\AudioM4A\AudioM4A.VSP` |
| `AudioMP3.VSP` | `0x2930` | `Z:\AudioMP4\AudioMP4.VSP` |

Der interne Projektname ist die letzte Pfadkomponente, getrennt durch den Windows-Pfadseparator `\`. Die externe Benennung der VSP-Datei ist keine Eigenschaft der gespeicherten Nutzlast. `AudioMP3.VSP` enthält daher den internen Namen `AudioMP4.VSP`.

Die Positionen in dieser Tabelle sind Belegadressen, keine festen Formatkonstanten. Der Projektpfad ist nicht mit dem nachfolgenden Quellenpfadschema gleichgesetzt.

## 5. Medienquellen

### 5.1 Pfadstruktur

Für die beobachteten externen Quellenpfade gilt:

| Adresse | Bytes | Darstellung | Bedeutung | Status |
|---|---:|---|---|---|
| `P` | 1 | uint8 | `L`, Zahl der folgenden Pfadbytes | CONFIRMED |
| `P + 1` | `L` | ASCII | Vollständiger Windows-Pfad der Quelle | CONFIRMED |
| `E = P + 1 + L` | variabel | Binärdaten | Nachfolgender Metadatenbereich; vollständige Struktur offen | UNKNOWN / OPEN |

Der Pfadbereich enthält keinen mitgezählten Nullabschluss. Direkt danach können druckbare Metadatenbytes stehen; solche Bytes gehören nicht mehr zum Pfad. Die Lage des Längenbytes ist nicht für alle Quellen konstant.

| Datei / Verwendung | `P` | `L` | `E` | Quellpfad |
|---|---:|---:|---:|---|
| `Test1`–`Test4`, Video | `0xC6E` | 40 | `0xC97` | `D:\VideoEdit\_ToDo\2019 Mai\P1000168.MP4` |
| `Test4`, Audio | `0x1C86` | 40 | `0x1CAF` | Derselbe MP4-Pfad |
| `Test30p2` | `0xC6E` | 24 | `0xC87` | `Z:\Test30p2\IMGA0661.MP4` |
| `Test60p` | `0xC6E` | 34 | `0xC91` | `Z:\Test60p\VID_20211031_143656.mp4` |
| `AudioM4A` | `0x17AC` | 50 | `0x17DF` | `Z:\AudioM4A\10 Years - Wasteland (128kbit_AAC).m4a` |
| `AudioMP3` | `0x17AC` | 61 | `0x17EA` | `Z:\AudioMP4\3 Doors Down - Behind Those Eyes (64kbit_MP3).mp3` |

Alle beobachteten Pfade beginnen mit Laufwerksbuchstabe, Doppelpunkt und Backslash. Kodierung und Darstellung von UNC-Pfaden, relativen Pfaden, Nicht-ASCII-Zeichen und Pfaden mit mehr als 255 Bytes sind UNKNOWN / OPEN. Die 1-Byte-Längenangabe definiert nur die maximale darstellbare Länge dieses beobachteten Pfadfelds; sie belegt keine allgemeine VSP-Pfadbegrenzung.

### 5.2 Quellen und Verwendungen

Eine MP4-Quelle kann Bild und Ton enthalten. `Test4.VSP` enthält zwei length-prefixed Vorkommen desselben MP4-Pfads in unterschiedlichen Record-Kontexten. Der zweite Kontext besitzt einen Audio-Descriptor und die in Kapitel 7 beschriebenen Timing-Felder.

Damit ist die Unterscheidung zwischen Quelldatei und Timeline-Verwendung erforderlich. Ein Pfadvorkommen allein bezeichnet weder zwingend eine neue Quelldatei noch eine belegte Spur. Ein eigenständiges universelles MediaKind-Feld oder eine feste Zuordnung von numerischen Codec-Kennungen ist nicht identifiziert. Dateiendungen sind Bestandteil des Pfadtexts und keine gesonderten Streamtyp-Felder.

## 6. Audio-Descriptor hinter dem Quellenpfad

### 6.1 Felder

Die Bezugsadresse ist `E`, unmittelbar nach dem Quellenpfad. Die folgenden Felder sind in `AudioM4A.VSP`, `AudioMP3.VSP` und im Audio-Kontext von `Test4.VSP` CONFIRMED.

| Adresse | Bytes | Darstellung | Bedeutung | Einheit |
|---|---:|---|---|---|
| `E + 0x1E` | 2 | uint16 LE | Kanalzahl | Kanäle |
| `E + 0x20` | 4 | uint32 LE | Samplingrate | Samples je Sekunde und Kanal |
| `E + 0x24` | 4 | uint32 LE | Dekodierte PCM-Datenrate | Bytes je Sekunde |
| `E + 0x28` | 2 | uint16 LE | Blockausrichtung | Bytes je Sampleblock über alle Kanäle |
| `E + 0x2A` | 2 | uint16 LE | Bittiefe | Bits je Sample und Kanal |

Der Bereich `E` bis `E + 0x1D` enthält weitere Metadaten, deren Feldaufteilung und Bedeutung nicht vollständig bestimmt sind. Die identifizierten Audiofelder reichen bis ausschließlich `E + 0x2C`; daraus folgt nicht, dass dort der ganze Record endet. Das gleiche relative Layout ist für Videoquellen ohne den beobachteten Audio-Kontext nicht allgemein belegt.

### 6.2 Belegte Werte und Raten

| Datei / Kontext | Kanäle | Samplingrate | PCM-Bytes/s | Blockausrichtung | Bits/Sample |
|---|---:|---:|---:|---:|---:|
| `AudioM4A.VSP` | 2 | 44100 | 176400 | 4 | 16 |
| `AudioMP3.VSP` | 2 | 22050 | 88200 | 4 | 16 |
| `Test4.VSP`, Audio | 2 | 48000 | 192000 | 4 | 16 |

In diesen Belegen gilt die Beziehung der dekodierten PCM-Darstellung:

```text
Blockausrichtung = Kanäle × Bits je Sample / 8
PCM-Bytes/s = Samplingrate × Blockausrichtung
```

Diese Beziehung beschreibt die beobachteten Daten. Sie definiert keine Zulässigkeitsgrenzen für alle Audioformate.

`E + 0x24` enthält keine komprimierte Quell-Bitrate. Ein VSP-Feld für diese Bitrate ist nicht identifiziert. Auch Codec, Container-ID und Audio-Frame-/Paketrate sind bislang keinem gesicherten eigenen Feld zugeordnet. Die aus Codec-Samplezahlen erklärbaren Werte 38,28125 beziehungsweise 43,06640625 sind keine Projekt- oder Video-Frameraten; ihre eigenständige binäre Speicherung ist hier nicht spezifiziert.

## 7. Schnitt- und Timeline-Felder

### 7.1 Video-Schnittbereich der vorhandenen Projekte

In `Test1`–`Test4`, `Test30p2` und `Test60p` liegen die folgenden Werte an absoluten Contents-Adressen. Die kontrollierten Trim-Varianten `Test1`–`Test3` belegen die Schnittbedeutung. Ein für beliebige Videoclips gültiger Record-Anfang und eine allgemeine Record-Längenstruktur sind noch nicht gesichert.

| Contents-Offset | Ausgewertete Bytes | Darstellung | Bedeutung | Status |
|---:|---:|---|---|---|
| `0xAF3` | 3 | uint24 LE | Quell-In-Point | CONFIRMED für `Test1`–`Test3`; konsistente Werte in den übrigen Video-Belegen |
| `0xAF7` | 3 | uint24 LE | Länge der referenzierten Quelle | STRONGLY INFERRED; 1111 bleibt bei den Trim-Varianten unverändert |
| `0xAFB` | 3 | uint24 LE | Verwendete Clip-Länge | CONFIRMED für `Test1`–`Test3`; konsistente Werte in den übrigen Video-Belegen |

Die Positionen haben Abstand vier Bytes. Das jeweils vierte Byte ist in den sechs Video-Belegen null. Ob die vollständigen Felder uint32 LE sind oder drei Wertbytes mit einem weiteren Feld enthalten, ist UNKNOWN / OPEN. Die Belege unterscheiden diese Varianten nicht. Es ist deshalb kein allgemeines 24-Bit-Maximum der Schnittwerte spezifiziert.

| Datei | Quell-In | Quellenlänge | Verwendete Länge | Abgeleitetes Quell-Out |
|---|---:|---:|---:|---:|
| `Test1.VSP` | 0 | 1111 | 1111 | 1111 |
| `Test2.VSP` | 638 | 1111 | 473 | 1111 |
| `Test3.VSP` | 638 | 1111 | 300 | 938 |
| `Test4.VSP` | 638 | 1111 | 300 | 938 |
| `Test30p2.VSP` | 0 | 90 | 90 | 90 |
| `Test60p.VSP` | 0 | 209 | 209 | 209 |

Die berechnete Schnittgrenze lautet:

```text
Quell-Out = Quell-In + verwendete Länge
```

Hier bezeichnet Quell-Out die Grenze unmittelbar nach dem verwendeten Bereich. Diese abgeleitete Grenze ist kein Nachweis eines zusätzlich gespeicherten Out-Felds. Die Interpretation in Projektframes passt zu `Test1`–`Test3`; eine Unterscheidung von Projekt- und Quellframes bei abweichenden Frameraten ist noch nicht belegt.

Die Werte an denselben Adressen in den Audio-only-Projekten lauten `513`, `0`, `0`. Damit belegen diese Adressen keine universell vorhandene Videoclip-Struktur. Auch die Position eines Videoclips auf der Timeline und seine Spur werden durch die drei Felder nicht bestimmt.

### 7.2 Beobachteter Audio-Timeline-Record

In `Test4.VSP`, `AudioM4A.VSP` und `AudioMP3.VSP` liegt der erste Pfadbyte des Audio-Kontexts relativ zu einer Bezugsadresse `R` bei `R + 0x184`. Somit gilt:

```text
P = R + 0x183
E = R + 0x184 + L
```

`R` bezeichnet den Beginn der beobachteten Struktur mit Wert `2`. Ob dies zugleich die Grenze eines vollständigen übergeordneten Records ist, bleibt offen.

| Offset zu R | Ausgewertete Bytes | Darstellung | Beobachtung / mögliche Bedeutung | Status |
|---:|---:|---|---|---|
| `0x00` | 4 | uint32 LE | Wert `2`, Kennung des beobachteten Record-Kontexts | Wert CONFIRMED; allgemeine Typbedeutung offen |
| `0x04` | 3 | uint24 LE | Kandidat für Timeline-In | STRONGLY INFERRED |
| `0x08` | 3 | uint24 LE | Kandidat für Quell-In | STRONGLY INFERRED |
| `0x0C` | 3 | uint24 LE | Weitere Quellen-/Längenangabe | UNKNOWN / OPEN |
| `0x10` | 3 | uint24 LE | Kandidat für verwendete Clip-Länge | STRONGLY INFERRED |
| `0x14` | 4 | uint32 LE | Wert `0x34`, Kennung im Audio-Kontext | Wert CONFIRMED; allgemeine Tag-Bedeutung offen |
| `0x183` | 1 | uint8 | Länge des Quellenpfads | CONFIRMED |
| `0x184` | `L` | ASCII | Quellenpfad | CONFIRMED |

Auch hier ist das vierte Byte jedes ausgewerteten Timing-Felds in allen drei Belegen null. Die Unterscheidung zwischen uint24 und uint32 sowie mögliche Einheitenwechsel sind offen. Zwischen `R + 0x18` und dem Pfad liegen noch nicht vollständig beschriebene Daten.

| Datei | R | `+0x04` | `+0x08` | `+0x0C` | `+0x10` |
|---|---:|---:|---:|---:|---:|
| `Test4.VSP` | `0x1B03` | 0 | 638 | 1113 | 173 |
| `AudioM4A.VSP` | `0x1629` | 1 | 0 | 7001 | 149 |
| `AudioMP3.VSP` | `0x1629` | 0 | 0 | 7650 | 151 |

Bei Interpretation als nominelle Projektframes ergibt `AudioM4A` aus Start `1` und Länge `149` die Timeline-Grenze `150`, entsprechend dem Kopftext `00:00:05.00`. `AudioMP3` ergibt aus Start `0` und Länge `151` die Grenze `151`, entsprechend `00:00:05.01`. Diese Übereinstimmungen stützen die Kandidatenbedeutung, ersetzen aber keine kontrollierten Varianten mit unabhängig verschobenen und getrimmten Audio-Clips.

`Test4` liefert unter derselben Interpretation Quell-In `638` und verwendete Länge `173`, somit Quell-Out `811`. Der Wert `1113` bei `+0x0C` ist damit kein passender Out-Point dieses Schnittbereichs. Ob er die Quellenlänge oder eine andere Grenze enthält, ist nicht gesichert. Die Werte `7001` und `7650` sind ebenfalls keiner bestätigten Bedeutung zugeordnet.

### 7.3 Spuren, Reihenfolge und Verknüpfungen

In den Audio-Projekten vorkommende Texte `Sprache` und `Musik1` bis `Musik8` bezeichnen verfügbare Trackdefinitionen, nicht jeweils einen belegten Track. Ihre Record-Struktur, numerischen Spur-IDs und Beziehungen zu Clip-Records sind UNKNOWN / OPEN.

Die folgenden Eigenschaften des Schnitts besitzen noch keine allgemeine binäre Definition:

- Zuordnung eines Clips zur Hauptvideo-, Overlay-, Sprach- oder Musikspur.
- Reihenfolge mehrerer Clips sowie gespeicherte Timeline-In-/Out-Felder für Video.
- Unterscheidung einer Quelle von mehreren Verwendungen derselben Quelle durch IDs oder Verweise.
- Verknüpfung beziehungsweise Entkopplung von Bild und Ton.
- Speicherung von Lücken, Projektende und gegebenenfalls separaten Arbeitsbereichen.
- Zeitbasis bei abweichenden Projekt- und Quellframeraten sowie bei verändertem Wiedergabetempo.

Bezeichnungen wie `Video 1` oder `Audio 1` und aus Reihenfolge abgeleitete Spurindizes begründen keine gespeicherten VSP-Spurzuordnungen. Das gemeinsame Auftreten desselben MP4-Pfads in `Test4` belegt gemeinsame Quelldaten, aber noch keine explizite Link-ID zwischen den Verwendungen.

## 8. Noch benötigte Projektkonstellationen

Die folgenden Projektdateien würden die fehlenden Strukturen des Schnittformats voneinander unterscheidbar machen. Die Varianten sollten jeweils dieselbe VideoStudio-Version und dieselben Quellen verwenden und sich nur in der angegebenen Eigenschaft unterscheiden. Zu jeder Datei werden die eingestellte Projekt-FPS, Quellen-FPS, Spur, Timeline-Position und Quell-In-/Out-Grenzen benötigt. Dies beschreibt benötigte Analysebelege; automatisierte Tests sind nicht Bestandteil des Vorhabens.

| Priorität | Projektkonstellationen | Zu identifizierende Felder / Beziehungen |
|---|---|---|
| 1 | Leeres Projekt - Test0101 ; dieselbe Quelle nur in der Medienbibliothek - Test0102 ; anschließend einmal auf der Timeline - Test0103 | Bibliotheksquelle gegenüber Clip-Verwendung; Zähler, Record-Grenzen und Verweise |
| 1 | Ein Video ohne Trim bei Timeline-Start 0 - Test0101; derselbe Clip um 10 Sekunden verschoben - Test0201 | Video-Timeline-In, Lücke vor dem Clip und mögliche Positionsduplikate |
| 1 | Ein Video mit nur geändertem Quell-In - Test0301; nur geändertem Quell-Out - Test0302; anschließend beiden Änderungen bei gleicher Timeline-Position - Test0303 Test0304| In, Out, Dauer, Quellenlänge und Einheit der Felder |
| 1 | Zwei gleiche Clips hintereinander - Test0401; dieselben Clips mit Lücke - Test0402; drei Verwendungen derselben Quelle mit unterschiedlichen Quellbereichen - Test0403 | Clipanzahl, Record-Verkettung, Reihenfolge, Wiederverwendung und Quellen-IDs |
| 1 | Zwei verschiedene Quellen hintereinander - Test0501; Reihenfolge vertauscht - Test 0501; zusätzlich eine unbenutzte Quelle in der Bibliothek | Quelle-zu-Clip-Zuordnung unabhängig von Pfad- und Bibliotheksreihenfolge |
| 1 | Ein Audio-Clip bei Start 0 - Audio0601; um 2 Sekunden verschoben - Audio0602; nur links getrimmt - Audio0603; nur rechts getrimmt - Audio0605| Bedeutung und Einheit von Audio `+0x04`, `+0x08`, `+0x0C`, `+0x10` |
| 1 | Dieselbe lange Audioquelle mit verschiedenen kurzen Schnittbereichen auf 2 Spuren - Audio0701;| Quellenlänge gegenüber Out-Point oder Bereichsgrenze bei Audio `+0x0C` |
| 1 | Identischer Clip auf Hauptvideo- und Overlay-Spur - Test0802; zwei gleichzeitig belegte Overlay-Spuren | Numerische Track-IDs, Spurarten, Clip-zu-Track-Verweise |
| 1 | Derselbe Audio-Clip jeweils auf Sprachspur, Musik1 mit unterschiedlichen in/out schnitten - Audio0801; anschließend zwei gleichzeitig belegte Musikspuren | Belegte Audio-Spuren gegenüber Trackdefinitionen; tatsächliche Spurzuordnung |
| 1 | Video mit eingebettetem Ton ; Ton getrennt - Test0901; Bild nicht nur Ton  verschoben - Test0902; separate Audioquelle hinzugefügt - Test0903 | Link-IDs, Quellenwiederverwendung, eigenständige Clip-Records und Entkopplung |
| 1 | Clip mit bekannter Timeline-Grenze; Arbeitsbereich unabhängig davon geändert; Projekt gespeichert, Clip verkürzt und erneut gespeichert | Bedeutung des Kopf-Zeittexts, Projektende, Arbeitsbereich und Abweichung wie bei `Test60p` |
| 2 | 25-, 29,970-, 30-, 50-, 59,940- und 60-fps-Projekte mit identischen nominellen Schnittpunkten; Drop-Frame-Einstellung variiert, soweit verfügbar | Frame-Dauer, nominelle Zählbasis, `:`/`.`-Schreibweise und Drop-Frame-Kennung |
| 2 | Projekt und Quelle mit gleicher FPS; dieselbe Quelle in einem Projekt mit anderer FPS | Projektframes gegenüber Quellframes, Schnittumrechnung und gespeicherte Clip-FPS |
| 2 | Lange Quelle mit In-Point beziehungsweise Timeline-Position über `0xFFFFFF` Frames, soweit in VideoStudio darstellbar | Tatsächliche Breite der vier Bytes umfassenden Timing-Slots; uint24 gegenüber uint32 |
| 2 | Projekte mit 1280×720, 1920×1080 und 3840×2160; ansonsten gleicher Inhalt | Breiten-/Höhenfelder unabhängig vom bisherigen FullHD-Korpus |
| 2 | Gleicher Schnitt bei Wiedergabetempo 100 %, 50 % und 200 %, sofern Tempoänderung zum Schnittumfang gehört | Verhältnis von Quellenbereich und Timeline-Länge; Tempofeld beziehungsweise getrennte Zeitbasen |
| 2 | Identisches Projekt vor und nach Entfernen eines Clips und vor und nach Hinzufügen einer unbenutzten Quelle | Aktive Records gegenüber verbliebenen Daten; Zähler und Löschmarkierungen |
| 3 | Identische Quellen mit kurzen und langen Pfaden, Leerzeichen, Umlauten, UNC-Pfad und mehr als 255 Pfadbytes, soweit speicherbar | Stringkodierung, Längenformen, Pfadvarianten und alternative Quellen-Records |
| 3 | Identischer Schnitt mit Mono- und Stereo-Audio, 22,05/44,1/48 kHz sowie 16/24/32 Bit; Quelle jeweils bekannt | Descriptorvarianten und Feldzuordnung außerhalb der drei bisherigen Audio-Kontexte |
| 3 | Gleiche Schnittkonstellation mit MP4, MOV, AVI und weiteren benötigten Quellencontainern | Containerabhängige Recordvarianten und stabile Schnittfelder |
| 3 | Projekt per „Speichern unter“ umbenannt; nur extern umbenannt; in anderem Ordner gespeichert | Interner Projektpfad, Namensfelder, Pfadduplikate und übergeordnete Record-Struktur |
| 3 | Gleicher einfacher Schnitt in weiteren VideoStudio-Versionen, einschließlich erneut gespeicherter Altprojekte | Bedeutung der Versionskennung und Gültigkeitsgrenzen der beschriebenen Layouts |

Transitions und Filter werden in diesen Konstellationen nicht hinzugefügt. Ziel der weiteren Analyse ist eine vollständige Definition der Quellen-, Spur- und Schnittbeziehungen innerhalb des hier festgelegten Umfangs.

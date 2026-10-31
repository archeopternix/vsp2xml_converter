# Corel VideoStudio VSP – Formatspezifikation für Schnittdaten

Stand: 25. Oktober 2026. V25-Nachweise aus der bisherigen Analyse; V9-Ergänzung anhand des aktuellen Parsers.

## 1. Geltungsbereich und Nachweisstand

Diese Spezifikation beschreibt die bislang identifizierten binären Strukturen der vorliegenden Corel-VideoStudio-Projektdateien. Der Fokus liegt auf Projekt-Zeitbasis, Medienquellen, Spurzuordnung, Quellbereichen und Positionen auf der Timeline. Transitions, Filter und Tempoänderungen liegen außerhalb des Geltungsbereichs. Ihre Records und Parameter werden hier nicht spezifiziert. Die Abschnitte 1–8 beschreiben `V25.00`. Abschnitt 9 beschreibt separat das unterstützte `9.00`-Layout und dessen eingeschränkten Nachweisstand.

Es handelt sich um eine partielle Reverse-Engineering-Spezifikation. Die beschriebenen VSP-Felder sind für die genannten Belegdateien nachgewiesen; ihre unveränderte Verwendung in anderen Versionen und Projektkonstellationen ist damit nicht belegt. Unbekannte Bytes sind nicht automatisch Padding oder reservierte Felder.

Die Kennzeichnungen gelten jeweils für die konkrete Aussage über Position, Darstellung oder Bedeutung:

| Status | Bedeutung |
|---|---|
| CONFIRMED | In den angegebenen Belegdateien direkt beobachtet oder durch kontrollierte Schnittvarianten belegt. |
| STRONGLY INFERRED | Interpretation passt zu den Beobachtungen; alternative Bedeutungen sind noch nicht ausgeschlossen. |
| UNKNOWN / OPEN | Feldbreite, Bedeutung, Verknüpfung oder Gültigkeit noch nicht bestimmt. |
| STANDARD | Bestandteil des Microsoft-Containerformats MS-CFB, unabhängig von der VSP-Nutzlast. |

Die bestehende Strukturbeschreibung wurde mit dem aktuellen Quellcode abgeglichen und die 34 verfügbaren Dateien binär eingesehen. Eine im Quellcode verwendete Interpretation allein begründet keinen Status CONFIRMED. APIs, Datenmodelle des Konverters, Eingabeprüfungen und Exportverfahren sind nicht Bestandteil dieser Formatspezifikation.

### 1.1 Belegdateien

Die ursprünglichen acht Dateien enthalten die ASCII-Kennung `V25.00`, einen CFB-Container der Version 3 und einen Stream `Contents`. Die Auflösung beträgt jeweils 1920 × 1080.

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

Die Dateien befinden sich im Verzeichnis `internal/vsp/testdata/`. Ihre Namen sind Belegbezeichnungen und keine Formatkennungen.

### 1.2 Neue Schnittvarianten und tatsächlich gespeicherte Zustände

Die 26 zusätzlichen Dateien besitzen ebenfalls `V25.00`, 1920 × 1080 und einen CFB-Container der Version 3. Alle verwenden den Projekt-FPS-Rohwert `29970` und die nominelle Framezählbasis 30. Die Tabelle nennt die Summe der Clip-Zähler der Spurgruppen, nicht die Zahl der Quellen oder Trackdefinitionen.

| Datei | Contents-Bytes | Clip-Records | Kopf-Zeittext |
|---|---:|---:|---|
| `Audio0601.VSP` | 11431 | 1 | `00:06:15.05` |
| `Audio0602.VSP` | 11431 | 1 | `00:06:17.05` |
| `Audio0603.VSP` | 11363 | 1 | `00:06:00.03` |
| `Audio0604.VSP` | 11363 | 1 | `00:06:00.03` |
| `Audio0605.VSP` | 11431 | 1 | `00:00:16.12` |
| `Audio0701.VSP` | 12653 | 3 | `00:00:16.26` |
| `Audio0801.VSP` | 12653 | 3 | `00:00:16.26` |
| `Test0101.VSP` | 10718 | 0 | `00:00:00.00` |
| `Test0102.VSP` | 10718 | 0 | `00:00:00.00` |
| `Test0103.VSP` | 11964 | 1 | `00:00:11.22` |
| `Test0201.VSP` | 11964 | 1 | `00:00:22.11` |
| `Test0301.VSP` | 11964 | 1 | `00:00:11.22` |
| `Test0302.VSP` | 11964 | 1 | `00:00:09.04` |
| `Test0303.VSP` | 11964 | 1 | `00:00:08.20` |
| `Test0304.VSP` | 11964 | 1 | `00:00:06.12` |
| `Test0401.VSP` | 13210 | 2 | `00:00:23.14` |
| `Test0402.VSP` | 13210 | 2 | `00:00:26.20` |
| `Test0403.VSP` | 14456 | 3 | `00:00:07.21` |
| `Test0501.VSP` | 13210 | 2 | `00:00:15.07` |
| `Test0502.VSP` | 13210 | 2 | `00:00:15.07` |
| `Test0802.VSP` | 14456 | 3 | `00:00:07.15` |
| `Test0901.VSP` | 12611 | 2 | `00:00:03.15` |
| `Test0902.VSP` | 12611 | 2 | `00:00:05.03` |
| `Test0903.VSP` | 13289 | 3 | `00:00:05.03` |
| `Test1001.VSP` | 14456 | 3 | `00:00:11.02` |
| `Test1002.VSP` | 13210 | 2 | `00:00:07.23` |

Die Zuordnungen `Test0103` als ungetrimmte Videobasis und `Test0502` als vertauschte Quellenreihenfolge sind vom Ersteller bestätigt. Maßgeblich sind auch für die Trim-Varianten die gespeicherten Werte: `Test0301` entspricht dem ungetrimmten Ausgangszustand, `Test0302` verändert Quell-In, `Test0303` kürzt das Ende und `Test0304` kürzt beide Seiten. `Test0201` beginnt bei Frame 319, nicht bei exakt zehn nominellen Sekunden.

`Test0103` und `Test0301`, `Audio0603` und `Audio0604` sowie `Audio0701` und `Audio0801` unterscheiden sich im `Contents`-Stream jeweils ausschließlich in der Zeichenfolge des internen Projektnamens. Diese Paare liefern keine voneinander unabhängigen Strukturvarianten.

### 1.3 Zusätzliches Praxisprojekt: 2022 Ostern Ingolstadt

`2022 Ostern Ingolstadt.VSP` besitzt ebenfalls die Kennung `V25.00`. Der `Contents`-Stream umfasst 35372 Bytes. Der FPS-Rohwert bei `0x45` beträgt 59999, die Auflösung 1920 × 1080 und der Kopf-Zeittext `00:01:20:10`. Die Hauptvideogruppe enthält 14 Records, Titel1 einen gezählten Eintrag und Musik1 vier Audio-Records. Es sind neun verschiedene Videoquellen und eine M4A-Quelle vorhanden.

Die folgenden Abweichungen sind direkt in dieser Datei beobachtet; sie erweitern die Aussagen zum ursprünglichen 34-Dateien-Korpus nur für diese konkrete Variante:

- Der erste Videorecord beginnt unverändert bei `R = 0xAEB`. Bei `R + 0x78` steht uint32 1; bei `R + 0x93` folgt die Bytefolge `07 44 65 53 68 41 6B 45` (Längenbyte 7 und `DeShAkE`). Die vollständige Struktur und Bedeutung dieses Effektbereichs ist UNKNOWN / OPEN.
- Das erste Pfadlängenbyte liegt bei `0xDED`, also `R + 0x302` statt `R + 0x183`. Die Differenz beträgt `0x17F` = 383 Bytes. Der Pfad umfasst 65 Bytes; `E = 0xE2F`. Die zweite Pfadkopie liegt wie bisher bei `E + 0xEC`, der Wert bei `E + 0x48` beträgt 2 und der Record endet bei `E + 0x32E = 0x115D`. Diese Positionen und Werte sind CONFIRMED für diesen Record.
- Die übrigen 13 Videorecords besitzen den bisherigen Pfadoffset und jeweils 1267 Bytes Gesamtlänge. Der letzte endet bei `0x51B4`; danach folgen der bekannte Gruppenabschluss und der Name `Video`.
- Die Titel1-Gruppe beginnt bei `0x5C8A` mit Gruppenkennung 7 und Zähler 1. Zwischen `0x5C92` und ausschließlich `0x6A43` liegen 3505 Bytes Titel-Nutzdaten, unter anderem mit den Strings `UVS `, `FADE`, `Fade.dll` und `CLRBT`. Der Inhalt und seine interne Record-Aufteilung bleiben UNKNOWN / OPEN. Bei `0x6A43` folgt der bekannte Gruppenabschluss, bei `0x6A65` der Name `Titel1` und bei `0x6A6B` die nächste Gruppe mit Kennung 8. Die Gruppengrenzen sind direkt beobachtet; ein allgemeines Titellayout ist daraus nicht belegt.
- Die vier Musikrecords beginnen bei `0x6AD4`, `0x6DC6`, `0x7074` und `0x7366`. Ihre Timeline-In-Werte betragen 0, 1534, 1810 und 2050; die Längen 1534, 276, 240 und 357. Audio-Descriptor und gezählte Eintragsfolge entsprechen dem bisherigen Layout. Die M4A-Quelle besitzt 44100 Hz, zwei Kanäle, 16 Bit und 176400 PCM-Bytes/s.

Die Videopositionen enden bei 2410, die Musikpositionen bei 2407. Der Kopf-Zeittext ergibt dagegen bei nominell 60 FPS 4810 Frames. Die Zuordnung zwischen diesen Schnittzählern, der Kopf-Zeitbasis und realen Sekunden ist UNKNOWN / OPEN. Eine automatische Verdoppelung der Clip-Werte oder Änderung der Projekt-FPS ist durch diese Datei allein nicht abgesichert. Die nachfolgenden Tabellen zu festen Pfadoffsets und Record-Längen beziehen sich weiterhin auf den ursprünglichen Korpus, sofern diese Variante nicht ausdrücklich genannt ist.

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
| `R` | Contents-Adresse des Clip-Record-Anfangs; für Video und Audio gemeinsam verwendet. |
| `T` | Contents-Adresse des Spurgruppen-Headers. |
| `F` | Contents-Adresse des beobachteten 33-Byte-Abschlussbereichs nach den Clip-Records einer Spurgruppe. |
| `uint8` / `uint16 LE` / `uint32 LE` / `uint64 LE` | Vorzeichenlose Zahl mit 1 / 2 / 4 / 8 Bytes. |
| `uint24 LE` | Wert aus drei Bytes: `b0 + 256*b1 + 65536*b2`. Bei Timing-Feldern ist die tatsächliche Speicherbreite noch offen. |
| Frame | Diskrete Position beziehungsweise Länge; die Zuordnung zur jeweiligen Zeitbasis wird pro Feld beschrieben. |

Eine Medienquelle bezeichnet eine referenzierte Datei. Ein Clip bezeichnet eine Verwendung eines Quellbereichs auf der Timeline. Mehrere Quellenpfad-Vorkommen können dieselbe Datei betreffen. Weder die Zahl der Pfadvorkommen noch die Zahl der Tracknamen bestimmt die Anzahl der Clips oder belegten Spuren.

## 3. OLE/CFB-Container

### 3.1 Header und Sektoren

Die VSP-Dateien verwenden Microsoft Compound File Binary Format. Die folgenden Containerfelder sind STANDARD; die 34 Belegdateien verwenden 512-Byte-Sektoren. Der 512-Byte-Header beginnt bei Dateiadresse Null. Die CFB-Version ist unabhängig von der VSP-Kennung `V25.00`.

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

In allen 34 Belegdateien sind `Root Entry` und der Stream `Contents` vorhanden. Die fachliche VSP-Nutzlast liegt in `Contents`. Die Adressen der folgenden Kapitel beziehen sich auf dessen logische Bytes, nicht auf CFB-Sektorpositionen oder Dateiadressen. Zusätzliche VSP-Streams und deren Bedeutung sind durch diese Dateien nicht belegt.

## 4. Projektkopf

### 4.1 Feldübersicht

| Contents-Offset | Bytes | Darstellung | Bedeutung | Nachweis |
|---:|---:|---|---|---|
| `0x00` | 1 | uint8 | Beobachtet `6`; wahrscheinlich Länge der folgenden Versionskennung | Wert CONFIRMED, Längenbedeutung STRONGLY INFERRED; alle 34 Dateien |
| `0x01` | 6 | ASCII | Kennung `V25.00` | Lage und Text CONFIRMED; alle 34 Dateien |
| `0x07` | 2 | Bytefolge | Beobachtet `00 00`; Bedeutung offen | UNKNOWN / OPEN; alle 34 Dateien |
| `0x09` | 1 | uint8 | Beobachtet `11`; wahrscheinlich Länge des folgenden Zeittexts | Wert CONFIRMED, Längenbedeutung STRONGLY INFERRED; alle 34 Dateien |
| `0x0A` | 11 | ASCII | Projektbezogener Zeittext, siehe 4.3 | Text und Lage CONFIRMED; genaue Semantik teilweise offen |
| `0x45` | 4 | uint32 LE | Projekt-Framerate × 1000 | CONFIRMED; alle 34 Dateien |
| `0x49` | 2 | uint16 LE | Projektbreite in Pixeln | CONFIRMED im vorhandenen 1920×1080-Korpus; andere Auflösungen offen |
| `0x4B` | 2 | uint16 LE | Projekthöhe in Pixeln | CONFIRMED im vorhandenen 1920×1080-Korpus; andere Auflösungen offen |

Ob `V25.00` eine reine Dateiformatversion, eine Produktversion oder eine kombinierte Kennung bezeichnet, ist UNKNOWN / OPEN. Die Aussagen dieses Abschnitts gelten für das V25-Korpus; die abweichende Kennung `9.00` wird in Abschnitt 9 behandelt. Die unbeschriebenen Bereiche zwischen den Kopffeldern besitzen noch keine gesicherte Felddefinition.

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
| `Test30p2`, `AudioM4A`, `AudioMP3` und alle neuen Schnittvarianten | 33367 | Mikrosekunden pro Frame | ca. 29,9697 fps |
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

Die Zählbasis 30 ist durch die um zwei Sekunden verschobene Audio-Variante mit einer Änderung von 60 Frames bestätigt; 60 bleibt durch die älteren Schnittvarianten gestützt. Die Deutung von `FF` als Frameanteil wird durch die Schnittwerte bestätigt. Der Punkt allein belegt keine Dezimalsekunden. Welche Projekteigenschaft die Wahl des Trennzeichens bestimmt, ist UNKNOWN / OPEN. Ein Drop-Frame-Merkmal ist bislang nicht identifiziert.

Bei `Test60p.VSP` ergeben sich 389 nominelle Frames, während der Video-Schnittbereich eine Länge von 209 Frames enthält. Beide Rohwerte sind vorhanden. Ob der Zeittext etwa die Projektlänge, einen anderen Bereich oder einen gespeicherten früheren Zustand bezeichnet, ist offen. Das Feld ist deshalb nicht universell als Clip-Dauer spezifiziert.

Die neuen Video-Varianten und die kurzen Audio-Schnittbereiche stimmen mit dem größten `Timeline-In + Clip-Länge` überein. Die Clip-Anfänge sind absolute Positionen; das Projektende ergibt sich daher nicht aus der Summe der Längen aller Spuren. Beispiele sind `Test0201` mit `319 + 352 = 671`, `Test0402` mit `448 + 352 = 800` und `Test0802` mit `120 + 105 = 225` Frames.

Eine weitere belegte Abweichung besteht bei der langen MP3-Quelle: `Audio0601` enthält als Clip-Länge 11243, der Kopftext `00:06:15.05` entspricht nominell 11255 Frames. `Audio0602` enthält als Timeline-Ende 11303, der Kopftext entspricht 11315; `Audio0603` und `Audio0604` enthalten 10791 gegenüber nominell 10803. Die Differenz beträgt jeweils zwölf Frames. Bei `Audio0605`, `Audio0701` und `Audio0801` stimmen Kopftext und Clip-Ende dagegen überein. Die Ursache ist UNKNOWN / OPEN; eine universelle Umrechnung oder automatische Gleichsetzung beider Angaben ist durch diese Belege nicht definiert.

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

Die neuen Dateien enthalten Projektpfade unter `Z:\Tests\` mit der jeweiligen Dateibezeichnung. Die Positionen in dieser Tabelle sind Belegadressen, keine festen Formatkonstanten. Der Projektpfad ist nicht mit dem nachfolgenden Quellenpfadschema gleichgesetzt.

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

Damit ist die Unterscheidung zwischen Quelldatei und Timeline-Verwendung erforderlich. Ein Pfadvorkommen allein bezeichnet weder zwingend eine neue Quelldatei noch eine belegte Spur. Die Clip-Kennung `1` bezeichnet in den beobachteten Kontexten Video, `2` Audio (Kapitel 7). Sie bezeichnet die Verwendung, nicht exklusiv die Streams der Quelldatei. Eine universelle Codec-ID-Zuordnung ist nicht identifiziert. Dateiendungen sind Bestandteil des Pfadtexts und keine gesonderten Streamtyp-Felder.

### 5.3 Gespeicherter Video-Quellendescriptor

In allen vorliegenden Video-Records befindet sich hinter dem ersten Quellenpfad ein weiterer Metadatenbereich mit einer zweiten Pfadkopie und Eigenschaften der Videoquelle. Die folgenden relativen Adressen sind im Korpus CONFIRMED. Alle diese Video-Records enthalten bei `E + 0x48` den uint32-Wert 2; die Gültigkeit der folgenden Adressen bei anderen Werten ist offen.

| Adresse | Bytes | Darstellung | Beobachtung / Bedeutung | Status |
|---|---:|---|---|---|
| `E + 0xE8` | 4 | uint32 LE | Wert `0x174` = 372 vor dem Bereich mit der Pfadkopie | Wert CONFIRMED; Größen-/Typsemantik offen |
| `E + 0xEC` | variabel | ASCII mit Nullabschluss | Zweites Vorkommen desselben Quellenpfads | CONFIRMED im Video-Korpus; vollständige Feldbegrenzung offen |
| `E + 0x200` | 4 | uint32 LE | Quellen-Framezahl im Video-Descriptor | Werte CONFIRMED; Bedeutung STRONGLY INFERRED |
| `E + 0x204` | 2 | uint16 LE | Breite der Videoquelle | STRONGLY INFERRED |
| `E + 0x206` | 2 | uint16 LE | Höhe der Videoquelle | STRONGLY INFERRED |
| `E + 0x20C` | 4 | uint32 LE | Quellen-FPS-Rohwert; Interpretation `Wert / 1000` fps | STRONGLY INFERRED |

| Quelle / Belege | Descriptor-Framezahl | Quellauflösung | Quellen-FPS-Rohwert | Projekt-FPS-Rohwert | Clip-Kopf `R + 0x0C` |
|---|---:|---|---:|---:|---:|
| `MVI_0942.AVI`, `Test0103` und Schnittvarianten | 352 | 640 × 480 | 30000 | 29970 | 352 |
| `MVI_0946.AVI`, Mehrclip-, Overlay- und Abtrennvarianten | 105 | 640 × 480 | 30000 | 29970 | 105 |
| `MVI_0956.AVI`, `Test1001` | 99 | 640 × 480 | 30000 | 29970 | 99 |
| `MVI_0962.AVI`, `Test1001`/`Test1002` | 128 | 640 × 480 | 30000 | 29970 | 128 |
| `P1000168.MP4`, `Test1`–`Test4` | 1110 | 1920 × 1080 | 59940 | 59940 | 1111 |
| `IMGA0661.MP4`, `Test30p2` | 90 | 1920 × 1080 | 29970 | 29970 | 90 |
| `VID_20211031_143656.mp4`, `Test60p` | 419 | 1920 × 1080 | 60104 | 60104 | 209 |

Damit sind bei `Test0103` getrennte gespeicherte Raten vorhanden: 30,000 fps im Quellendescriptor gegenüber 29,970 fps im Projektkopf. Quellauflösung und Quellen-FPS bleiben bei Trimming, Verschiebung und Wiederverwendung derselben AVI-Quelle unverändert. Diese Eigenschaften gehören zur Quelle; sie beschreiben nicht die verwendete Clip-Länge.

Die Descriptor-Framezahl ist kein universelles Duplikat von `R + 0x0C`: Die MP4-Belege enthalten 1110 gegenüber 1111 beziehungsweise 419 gegenüber 209. Eine allgemeine Umrechnung zwischen Descriptor-Framezahl, Schnittzeitbasis und Kopf-Zeittext einschließlich Rundungsregeln ist UNKNOWN / OPEN. Insbesondere erklärt die Quellen-FPS allein die Abweichung in `Test60p` nicht, da Quellen- und Projekt-FPS dort denselben Rohwert besitzen.

## 6. Audio-Descriptor hinter dem Quellenpfad

### 6.1 Felder

Die Bezugsadresse ist `E`, unmittelbar nach dem Quellenpfad. Die folgenden Felder sind in `AudioM4A.VSP`, `AudioMP3.VSP`, im Audio-Kontext von `Test4.VSP` und in sämtlichen neuen Audio-Kontexten CONFIRMED.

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
| `Audio0601`–`Audio0605`, `Audio0701`, `Audio0801` | 2 | 22050 | 88200 | 4 | 16 |
| `Test0901`–`Test0903`, abgetrennter AVI-Ton | 1 | 44100 | 88200 | 2 | 16 |
| `Test0903`, zusätzliche M4A-Quelle | 2 | 44100 | 176400 | 4 | 16 |

In diesen Belegen gilt die Beziehung der dekodierten PCM-Darstellung:

```text
Blockausrichtung = Kanäle × Bits je Sample / 8
PCM-Bytes/s = Samplingrate × Blockausrichtung
```

Diese Beziehung beschreibt die beobachteten Daten. Sie definiert keine Zulässigkeitsgrenzen für alle Audioformate.

`E + 0x24` enthält keine komprimierte Quell-Bitrate. Ein VSP-Feld für diese Bitrate ist nicht identifiziert. Auch Codec, Container-ID und Audio-Frame-/Paketrate sind bislang keinem gesicherten eigenen Feld zugeordnet. Die aus Codec-Samplezahlen erklärbaren Werte 38,28125 beziehungsweise 43,06640625 sind keine Projekt- oder Video-Frameraten; ihre eigenständige binäre Speicherung ist hier nicht spezifiziert.

## 7. Schnitt- und Timeline-Felder

### 7.1 Gemeinsamer Clip-Kopf für Video und Audio

Die neuen kontrollierten Varianten belegen einen gemeinsamen Kopf ab Record-Anfang `R`. Für alle beobachteten Clip-Records liegt das Pfadlängenbyte bei `R + 0x183`, der erste Pfadbyte bei `R + 0x184`. Somit gilt `P = R + 0x183` und `E = R + 0x184 + L`.

| Offset zu R | Speicherbereich | Darstellung | Bedeutung | Status |
|---:|---:|---|---|---|
| `0x00` | 4 Bytes | uint32 LE | Clip-Kennung: `1` Video, `2` Audio | CONFIRMED für die belegten Clip-Kontexte |
| `0x04` | 4-Byte-Slot | untere 3 Bytes uint24 LE | Absoluter Timeline-In-Point | CONFIRMED durch Verschiebungen und Mehrclip-Projekte |
| `0x08` | 4-Byte-Slot | untere 3 Bytes uint24 LE | Quell-In-Point | CONFIRMED durch unabhängige Trim-Varianten |
| `0x0C` | 4-Byte-Slot | untere 3 Bytes uint24 LE | Ungekürzte Quellenlänge in der gespeicherten Schnittzeitbasis | CONFIRMED durch Vollbereich und unveränderten Wert bei unterschiedlichen Trims |
| `0x10` | 4-Byte-Slot | untere 3 Bytes uint24 LE | Verwendete Clip-Länge auf der Timeline | CONFIRMED durch Trim- und Mehrclip-Varianten |
| `0x14` | 4 Bytes | uint32 LE | Kennung der belegten Spur, siehe 7.4 | CONFIRMED für Hauptvideo, Overlay1/2, Sprache und Musik1 |
| `0x183` | 1 Byte | uint8 | Quellenpfadlänge `L` | CONFIRMED |
| `0x184` | L Bytes | ASCII | Quellenpfad dieses Clips | CONFIRMED |

Die bisher absolut beschriebenen Video-Adressen `0xAF3`, `0xAF7` und `0xAFB` entsprechen bei `R = 0xAEB` den relativen Feldern `+0x08`, `+0x0C`, `+0x10`. Sie sind keine universellen Adressen für sämtliche Videoclips. Ein zweiter Clip besitzt dieselben relativen Felder an seiner eigenen Record-Adresse.

Das vierte Byte aller Timing-Slots ist in den vorhandenen Belegen null. Die Belege unterscheiden uint32 LE nicht von drei Wertbytes mit einem weiteren Byte. Die logische Gesamtbreite und das Vorzeichen sind daher weiterhin UNKNOWN / OPEN; kein allgemeines 24-Bit-Maximum wird spezifiziert.

Für die vorhandenen Projekte ohne Tempoänderung sind die Schnittgrenzen halb offen:

```text
Quellbereich   = [Quell-In, Quell-In + Clip-Länge)
Timelinebereich = [Timeline-In, Timeline-In + Clip-Länge)
```

Die Out-Grenzen sind hier berechnet; ein zusätzlich gespeichertes universelles Quell-Out- oder Timeline-Out-Feld ist nicht identifiziert. Die neuen Projekte verwenden nominell 30 Frames je Sekunde. `Test0103` enthält im Projektkopf 29,970 fps und im Quellendescriptor 30,000 fps (5.3). Die Verschiebung um zwei Sekunden in `Audio0602` entspricht 60 gespeicherten Einheiten. Damit sind diskrete Schnittpositionen und eine nominelle 30er-Zählung belegt, jedoch keine universelle Zuordnung sämtlicher Quell-In- und Längenwerte zu nativen Quellframes oder eine allgemeine Umrechnung mit den gebrochenen FPS-Werten. Die MP4-Abweichungen in 5.3 bleiben dabei maßgeblich. Tempoänderungen gehören nicht zum Umfang.

### 7.2 Belegte Video-Schnittwerte

Die Quellen `MVI_0942.AVI` und `MVI_0946.AVI` liegen unter `D:\VideoEdit\_ToDo\2010 Hausbau\`. Die erste Quelle hat den gespeicherten Längenwert 352, die zweite 105.

| Datei / Clip | R | Quelle | Timeline-In | Quell-In | Quellenlänge | Clip-Länge | Quell-Out | Timeline-Out |
|---|---:|---|---:|---:|---:|---:|---:|---:|
| `Test0103` / `Test0301` | `0xAEB` | MVI_0942 | 0 | 0 | 352 | 352 | 352 | 352 |
| `Test0201` | `0xAEB` | MVI_0942 | 319 | 0 | 352 | 352 | 352 | 671 |
| `Test0302` | `0xAEB` | MVI_0942 | 0 | 78 | 352 | 274 | 352 | 274 |
| `Test0303` | `0xAEB` | MVI_0942 | 0 | 0 | 352 | 260 | 260 | 260 |
| `Test0304` | `0xAEB` | MVI_0942 | 0 | 68 | 352 | 192 | 260 | 192 |
| `Test0401`, 1 | `0xAEB` | MVI_0942 | 0 | 0 | 352 | 352 | 352 | 352 |
| `Test0401`, 2 | `0xFC9` | MVI_0942 | 352 | 0 | 352 | 352 | 352 | 704 |
| `Test0402`, 1 | `0xAEB` | MVI_0942 | 0 | 0 | 352 | 352 | 352 | 352 |
| `Test0402`, 2 | `0xFC9` | MVI_0942 | 448 | 0 | 352 | 352 | 352 | 800 |
| `Test0403`, 1 | `0xAEB` | MVI_0942 | 0 | 193 | 352 | 159 | 352 | 159 |
| `Test0403`, 2 | `0xFC9` | MVI_0942 | 159 | 296 | 352 | 56 | 352 | 215 |
| `Test0403`, 3 | `0x14A7` | MVI_0942 | 215 | 336 | 352 | 16 | 352 | 231 |
| `Test0501`, 1 | `0xAEB` | MVI_0946 | 0 | 0 | 105 | 105 | 105 | 105 |
| `Test0501`, 2 | `0xFC9` | MVI_0942 | 105 | 0 | 352 | 352 | 352 | 457 |
| `Test0502`, 1 | `0xAEB` | MVI_0942 | 0 | 0 | 352 | 352 | 352 | 352 |
| `Test0502`, 2 | `0xFC9` | MVI_0946 | 352 | 0 | 105 | 105 | 105 | 457 |
| `Test0802`, Hauptvideo | `0xAEB` | MVI_0946 | 0 | 0 | 105 | 105 | 105 | 105 |
| `Test0802`, Overlay1 | `0xFF8` | MVI_0946 | 62 | 0 | 105 | 105 | 105 | 167 |
| `Test0802`, Overlay2 | `0x150D` | MVI_0946 | 120 | 0 | 105 | 105 | 105 | 225 |
| `Test0901`–`Test0903`, Video | `0xAEB` | MVI_0946 | 0 | 0 | 105 | 105 | 105 | 105 |

Die Lücke in `Test0402` beträgt `448 - 352 = 96` Frames. Die Clips von `Test0401` schließen unmittelbar aneinander an. In `Test0403` sind drei unabhängige Verwendungen derselben Quelle mit unterschiedlichen Quellbereichen gespeichert. Die vertauschten Dateien `Test0501`/`Test0502` belegen, dass jeder Clip seinen eigenen Quellenpfad trägt; die Zuordnung hängt nicht von der ersten Quelle im Projekt ab.

Die älteren Video-Belege bleiben erhalten:

| Datei | R | Timeline-In | Quell-In | Quellenlänge | Clip-Länge | Quell-Out |
|---|---:|---:|---:|---:|---:|---:|
| `Test1.VSP` | `0xAEB` | 0 | 0 | 1111 | 1111 | 1111 |
| `Test2.VSP` | `0xAEB` | 0 | 638 | 1111 | 473 | 1111 |
| `Test3.VSP`, `Test4.VSP` | `0xAEB` | 0 | 638 | 1111 | 300 | 938 |
| `Test30p2.VSP` | `0xAEB` | 0 | 0 | 90 | 90 | 90 |
| `Test60p.VSP` | `0xAEB` | 0 | 0 | 209 | 209 | 209 |

#### Weitere schnittbezogene Video-Felder

| Adresse | Bytes | Darstellung | Beobachtete Bedeutung | Status |
|---|---:|---|---|---|
| `R + 0x166` | 4 | uint32 LE | Auf der Hauptvideospur: Länge der unmittelbar vorausgehenden Lücke | CONFIRMED im Hauptspur-Korpus |
| `E + 0x94` | 4 | uint32 LE | Zweites Vorkommen der verwendeten Clip-Länge im AVI-Kontext | CONFIRMED für die neuen AVI-Videoclips; andere Container offen |

`R + 0x166` enthält in `Test0201` den Wert 319, im zweiten Clip von `Test0402` den Wert 96 und in den direkt anschließenden Clips von `Test0401` den Wert 0. Es ist damit kein Duplikat des absoluten Timeline-In. In den beiden Overlay-Records von `Test0802` steht dort 0 trotz Starts 62 und 120; die Bedeutung ist nicht unverändert auf sämtliche Spurarten übertragbar. Bei den neuen AVI-Clips liegt das zweite Längenfeld wegen `L = 44` zugleich bei `R + 0x244`.

### 7.3 Belegte Audio-Schnittwerte

Die MP3-Quelle lautet `D:\Music\Aerosmith - Crazy (64 kbit_s).mp3`. Ihr Feld `R + 0x0C` bleibt in allen sieben neuen Audio-Projekten 11243, auch bei verschiedenen Quell-In-Points, kurzen Bereichen und mehreren Verwendungen auf zwei Spuren. Im ungetrimmten Clip entspricht die verwendete Länge diesem Wert. Damit ist die frühere Deutung als unbekannter Out-/Längenwert zugunsten der ungekürzten Quellenlänge aufgelöst.

| Datei / Verwendung | R | Spur | Timeline-In | Quell-In | Quellenlänge | Clip-Länge | Quell-Out | Timeline-Out |
|---|---:|---|---:|---:|---:|---:|---:|---:|
| `Audio0601` | `0x1629` | Sprache | 0 | 0 | 11243 | 11243 | 11243 | 11243 |
| `Audio0602` | `0x1629` | Sprache | 60 | 0 | 11243 | 11243 | 11243 | 11303 |
| `Audio0603`, `Audio0604` | `0x1629` | Sprache | 0 | 452 | 11243 | 10791 | 11243 | 10791 |
| `Audio0605` | `0x1629` | Sprache | 0 | 0 | 11243 | 492 | 492 | 492 |
| `Audio0701`, `Audio0801`, 1 | `0x1629` | Sprache | 142 | 442 | 11243 | 191 | 633 | 333 |
| `Audio0701`, `Audio0801`, 2 | `0x18DF` | Musik1 | 1 | 0 | 11243 | 141 | 141 | 142 |
| `Audio0701`, `Audio0801`, 3 | `0x1B64` | Musik1 | 333 | 1075 | 11243 | 173 | 1248 | 506 |
| `Test0901`, AVI-Ton | `0x1B07` | Sprache | 0 | 0 | 105 | 105 | 105 | 105 |
| `Test0902`, `Test0903`, AVI-Ton | `0x1B07` | Sprache | 48 | 0 | 105 | 105 | 105 | 153 |
| `Test0903`, zusätzliche M4A-Quelle | `0x1DBF` | Musik1 | 3 | 819 | 7600 | 104 | 923 | 107 |

Die Verschiebung `Audio0601` → `Audio0602` ändert `R + 0x04` von 0 auf 60, während Quell-In, Quellenlänge und Clip-Länge unverändert bleiben. `Test0901` → `Test0902` ändert den Audio-Start von 0 auf 48, während der Videoclip unverändert bleibt. Die neue M4A-Quelle in `Test0903` lautet `D:\Music\[Official Video] Little Drummer Boy - Pentatonix (192kbit_AAC).m4a`.

Auch die älteren Audio-Werte lassen sich nun nach derselben Feldbedeutung einordnen:

| Datei | R | Timeline-In | Quell-In | Quellenlänge | Clip-Länge |
|---|---:|---:|---:|---:|---:|
| `Test4.VSP` | `0x1B03` | 0 | 638 | 1113 | 173 |
| `AudioM4A.VSP` | `0x1629` | 1 | 0 | 7001 | 149 |
| `AudioMP3.VSP` | `0x1629` | 0 | 0 | 7650 | 151 |

Der Wert 1113 für den Audio-Kontext von `Test4` und der Videowert 1111 gehören zu verschiedenen Verwendungen derselben Quelle. Die Ursache ihrer Differenz ist nicht identifiziert; die Quellenlänge wird deshalb pro Clip-Kontext beschrieben und nicht als notwendigerweise identischer Wert aller Streams einer Datei.

### 7.4 Spurgruppen und Clip-Zähler

Die vorliegenden Streams enthalten zusammenhängende Spurgruppen. Die Reihenfolge der Gruppen ist Hauptvideo, 49 Overlay-Definitionen, zwei Titel-Definitionen, Sprache und acht Musikdefinitionen. Damit sind 61 Gruppen vorhanden, auch in den leeren Projekten. Titel werden hier nur als strukturell vorhandene Zwischenbereiche erwähnt; Titelinhalte gehören nicht zum Schnittumfang.

Für einen Gruppenanfang `T` gilt:

| Adresse | Bytes | Darstellung | Bedeutung | Status |
|---|---:|---|---|---|
| `T + 0x00` | 4 | uint32 LE | Gruppenkennung, siehe Tabelle unten | Werte CONFIRMED; global eindeutige ID-Semantik nicht belegt |
| `T + 0x04` | 4 | uint32 LE | Anzahl der Clip-Records in dieser Gruppe | CONFIRMED durch 0/1/2/3-Clip-Varianten |
| `T + 0x08` | variabel | Clip-Records | Genau die gezählte Folge von Verwendungen | CONFIRMED im beschriebenen Korpus |
| nach den Clip-Records, `F` | 33 | Binärbereich | Gruppen-Abschlussbereich | Lage und Länge CONFIRMED im Korpus; innere Semantik offen |
| `F + 0x21` | 1 | uint8 | Länge des nachfolgenden Spurnamens in Bytes | CONFIRMED |
| `F + 0x22` | variabel | Einbyte-Zeichenfolge | Spurname; kein mitgezählter Nullabschluss | CONFIRMED |

Der nächste Gruppen-Header beginnt unmittelbar nach dem letzten Byte des Spurnamens. Bei Clip-Zähler 0 beginnt der 33-Byte-Abschlussbereich bereits bei `T + 0x08`; seine Bytes sind kein Clip. Der erste Gruppen-Header liegt in allen verfügbaren Dateien bei `Contents + 0xAE3`, sein Clip-Zähler bei `0xAE7` und ein vorhandener erster Clip bei `0xAEB`.

Der Abschlussbereich enthält bei `F + 0x00` vier Nullbytes, bei `F + 0x04` den Wert 0 oder 5, bei `F + 0x08` den Wert `0x201` und anschließend 21 Nullbytes. Diese Werte definieren bisher keine bekannten Schnittparameter.

| Spurgruppe | Gruppenkennung bei T | Clip-Spurkennung bei R+0x14 | Belegstand |
|---|---:|---:|---|
| Video / Hauptvideo | 0 | 0 | CONFIRMED |
| Überlagerung1 | 1 | 1 | CONFIRMED durch `Test0802` |
| Überlagerung2 | 2 | 2 | CONFIRMED durch `Test0802` |
| Überlagerung3–49 | 3–49 | noch nicht belegt | Gruppenwerte vorhanden, keine belegten Clips |
| Titel1 / Titel2 | 7 / 8 | nicht Gegenstand der Schnittdefinition | Nur Position und Namen der Gruppen erfasst |
| Sprache | 9 | `0x34` = 52 | CONFIRMED durch Audio- und Abtrennvarianten |
| Musik1 | 10 | `0x35` = 53 | CONFIRMED durch `Audio0701`, `Audio0801`, `Test0903` |
| Musik2–8 | 11–17 | noch nicht belegt | Gruppenwerte vorhanden, keine belegten Clips |

Gruppenkennungen und Clip-Spurkennungen sind unterschiedliche Wertebereiche. Die Gruppenkennungen 7 bis 17 kommen bereits bei den Overlay-Definitionen vor und sind daher keine global eindeutigen Spur-IDs. Die Clip-Kennung 52 für Sprache stimmt mit der Position nach Hauptvideo, 49 Overlay- und zwei Titeldefinitionen überein; ein allgemeines Berechnungsschema für weitere Spuren bleibt STRONGLY INFERRED.

Der Spurname `Überlagerung` enthält das Einbytezeichen `DC` für `Ü`. Damit ist ASCII keine vollständige Beschreibung der Spurnamenkodierung. Die Belege unterscheiden Windows-1252 und ISO-8859-1 für dieses Zeichen nicht; eine allgemeine Codepage-Kennung ist UNKNOWN / OPEN.

#### Globale Angaben vor den Gruppen

| Contents-Adresse | Bytes | Darstellung | Beobachtung / Bedeutung | Status |
|---:|---:|---|---|---|
| `0xAC3` | 4 | uint32 LE | Wert 1 in den übrigen Dateien, 3 in `Test0802` | STRONGLY INFERRED: konfigurierte/aktive Video-Spurzahl einschließlich Hauptspur; kein Clip-Zähler |
| `0xAD7` | 4 | uint32 LE | 49, entsprechend den vorhandenen Overlay-Gruppen | STRONGLY INFERRED: Zahl der Overlay-Definitionen |
| `0xADB` | 4 | uint32 LE | 2, entsprechend den Titel-Gruppen | STRONGLY INFERRED: Zahl der Titel-Definitionen |
| `0xADF` | 4 | uint32 LE | 8, entsprechend den Musik-Gruppen | STRONGLY INFERRED: Zahl der Musik-Definitionen |

Ein leeres Projekt enthält ebenfalls den Wert 1 bei `0xAC3`. Dieser Wert ist daher keine Anzahl belegter Videospuren. Die Anzahl belegter Gruppen folgt aus deren eigenen Clip-Zählern: `Audio0701` und `Audio0801` enthalten einen Clip auf Sprache und zwei Clips auf Musik1; Musik2–8 haben Zähler 0. `Test0802` enthält je einen Clip auf Hauptvideo, Overlay1 und Overlay2.

### 7.5 Record-Grenzen und variable Größen

Innerhalb einer belegten Spurgruppe folgen die Clip-Records in den beobachteten Dateien unmittelbar aufeinander. Nach dem letzten Record beginnt der Abschlussbereich `F`. Das ist eine Aussage über die Gruppenstruktur; ein universelles Feld für die Record-Gesamtlänge wurde noch nicht identifiziert.

| Belegkontext | Beobachtete Record-Länge | Nachweis |
|---|---:|---|
| Neue AVI-Videoclips, Quellenpfad mit 44 Bytes | `0x4DE` = 1246 Bytes | Hauptvideo, mehrere Clips und beide Overlay-Gruppen |
| MP3, `Audio0601`, `Audio0602`, `Audio0605` | `0x2C9` = 713 Bytes | Gleiche Quelle, unterschiedliche Timeline-/Endschnittwerte |
| MP3, `Audio0603`, `Audio0604`, alle Clips in `Audio0701`/`Audio0801` | `0x285` = 645 Bytes | Gegenüber der anderen MP3-Form 68 Bytes kürzer |
| Abgetrennter AVI-Ton, `Test0901`–`Test0903` | `0x287` = 647 Bytes | Mono-Descriptor, Quellenpfad mit 44 Bytes |
| Zusätzliche M4A-Quelle, `Test0903` | `0x2A6` = 678 Bytes | Quellenpfad mit 75 Bytes |

#### Gezählter Bereich in Audio-Records

Alle 18 Audio-Records des Korpus enthalten nach dem Audio-Descriptor dieselbe Struktur. Ihre Grenzen stimmen mit dem nächsten Clip-Record beziehungsweise dem Gruppenabschluss `F` überein.

| Adresse | Bytes | Darstellung | Beobachtung | Status |
|---|---:|---|---|---|
| `E + 0x3E` | 4 | uint32 LE | Anzahl `K` der nachfolgenden Einträge; beobachtet 2 oder 3 | CONFIRMED |
| `E + 0x42` | `K × 0x44` | Folge von Einträgen | Jeder Eintrag belegt 68 Bytes | CONFIRMED |
| unmittelbar nach der Folge | 13 | Bytefolge | In allen Audio-Belegen null; danach endet der Clip-Record | Lage und Bytes CONFIRMED; Bedeutung offen |

Für den Anfang eines Eintrags `B = E + 0x42 + j × 0x44`, mit `0 ≤ j < K`, sind folgende Werte beobachtet: uint16 null bei `B + 0x00`, uint16 2 bei `B + 0x02` und uint32 bei `B + 0x04`. Der letzte dieser Werte beträgt im ersten Eintrag 0 und im letzten Eintrag die verwendete Clip-Länge. Bei drei Einträgen beträgt der mittlere Wert in den vorliegenden MP3-Records 351. Eine lokale Zeitposition ist dafür STRONGLY INFERRED; die weiteren Parameter und die semantische Art der Einträge sind nicht spezifiziert.

Die exklusive Endadresse der Audio-Records lautet im gesamten Korpus:

```text
Record-Ende = E + 0x42 + K × 0x44 + 0x0D
Record-Länge = 467 + L + 68 × K
```

`Audio0601`, `Audio0602` und `Audio0605` enthalten `K = 3`, die übrigen Audio-Records `K = 2`. Damit ist die zusätzliche Länge von 68 Bytes strukturell durch genau einen zusätzlichen Eintrag erklärt. Warum dieser Eintrag bei manchen Schnittzuständen erhalten bleibt und bei anderen entfällt, ist UNKNOWN / OPEN. Der gemeinsame Clip-Kopf und der erste Quellenpfad behalten ihre relativen Positionen.

Für alle vorliegenden Video-Records beträgt die Gesamtlänge `0x4B2 + L` Bytes: 1246 bei AVI-Pfadlänge 44, 1242 bei MP4-Pfadlänge 40, 1226 bei Pfadlänge 24 und 1236 bei Pfadlänge 34. Diese Beziehung beschreibt das beobachtete Video-Layout; eine allgemeine feste Record-Länge für beliebige VSP-Konstellationen ist damit nicht definiert.

In `Test0401` und `Test0402` liegen die Hauptspur-Records bei `0xAEB` und `0xFC9`; in `Test0403` zusätzlich bei `0x14A7`. In `Test0802` liegen die Records aufgrund der dazwischenliegenden Gruppenabschlüsse und Spurnamen bei `0xAEB`, `0xFF8` und `0x150D`. Eine allgemeine Record-Verkettung über Zeiger ist nicht identifiziert; die vorhandenen Belege zeigen gezählte, aufeinanderfolgende Records innerhalb der jeweiligen Gruppe.

### 7.6 Bibliotheksquellen, Quellenverweise und getrennte Bild-/Tonverwendungen

`Test0101` und `Test0102` besitzen jeweils 10718 Contents-Bytes, 61 Spurgruppen mit Clip-Zähler 0 und keine nachweisbaren Medienpfade im beobachteten Quellenpfadschema. Auch die Namen der AVI-Quellen sind weder als ASCII noch als UTF-16LE enthalten. Die Container enthalten jeweils nur `Root Entry` und `Contents`. Das Hinzufügen der Quelle zur Medienbibliothek belegt in diesen Dateien daher keinen identifizierbaren VSP-Quellenrecord. Ob Bibliotheksinformationen außerhalb der Projektdatei oder in anderer Form gespeichert werden, bleibt UNKNOWN / OPEN.

Erst `Test0103` enthält den AVI-Quellenpfad im Videoclip und den Hauptspur-Zähler 1. Gegenüber `Test0102` wächst der Stream um exakt 1246 Bytes, entsprechend dem beobachteten Videorecord. Die Vergleichspaare `Test0401`/`Test0403` und `Test0501`/`Test0502` belegen mehrere eigenständige Verwendungsrecords mit jeweils zugehörigem Pfad. Eine zusätzliche universelle Quellen-ID oder eine Bibliothekstabelle ist daraus nicht abgeleitet.

`Test0901` enthält getrennte Video- und Audio-Records derselben AVI-Quelle auf Hauptvideo und Sprache. `Test0902` verschiebt nur den Audio-Record um 48 Frames. `Test0903` fügt einen eigenen Musik1-Record für die M4A-Quelle hinzu. Die schnittbezogenen Videofelder bleiben dabei unverändert. Damit sind unabhängige Bild-/Tonbereiche und Quellenzuordnungen belegt.

Eine explizite Link-ID zwischen Bild und Ton ist noch nicht bestimmt. Bei `R + 0x74` steht in den normalen Hauptvideoclips der Wert 4, im Video-Kontext von `Test0901`–`Test0903` der Wert 9; bei `R + 0xC0` wechselt `FFFFFFFF` zu `00000000`. Dieselben Werte 9/0 kommen in den Overlay-Records von `Test0802` vor. Diese Beobachtung allein definiert daher weder eine Link-ID noch ein allgemeines Entkopplungsflag. Die Bedeutung der betroffenen Metadaten bleibt UNKNOWN / OPEN.

## 8. Untersuchung der offenen Schnittkonstellationen

Die 34 Dateien decken Quellenzuordnung, Trimming, Verschiebungen, mehrere Clip-Verwendungen, Video-Overlays, belegte Audiospuren, getrennte Bild-/Tonbereiche und das Löschen eines mittleren Videoclips ab. Die folgenden Ergebnisse beziehen sich auf diese gespeicherten Zustände. Offene Feldbedeutungen begründen nicht automatisch einen Bedarf an weiteren Projektvarianten.

### 8.1 Ergebnisse mit den vorhandenen Varianten

| Frage | Untersuchungsergebnis | Verbleibende Grenze |
|---|---|---|
| Lücken und Timeline-Positionen | `R + 0x04` enthält den absoluten Start. Auf Hauptvideo enthält `R + 0x166` die vorausgehende Lücke: 319 in `Test0201`, 96 beim zweiten Clip in `Test0402`, 0 bei direkt anschließenden Clips. Audio0602 beginnt bei 60; der abgetrennte Ton in `Test0902` bei 48. `Test0901` hat beide Starts bei 0 und keine vorangestellte Lücke. | Die Overlay-Starts 62/120 in `Test0802` stehen nur im absoluten Startfeld; `R + 0x166` ist dort 0. Das Lückenfeld ist nicht universell für jede Spurart definiert (7.2). |
| Projekt-FPS gegenüber Clip-FPS | Eigenes Quellen-FPS-Feld bei `E + 0x20C` identifiziert: `Test0103` enthält 30000 gegenüber 29970 im Projektkopf. Quellauflösung und zusätzliche Descriptor-Framezahl sind ebenfalls lokalisiert (5.3). | Bedeutung der Medienwerte STRONGLY INFERRED; universelle Zeitbasisumrechnung und Rundung offen. Descriptor-Framezahl und Clip-Kopf-Länge sind in den MP4-Belegen teilweise verschieden. |
| Belegte Audiospuren | `Audio0801` enthält einen Clip auf Sprache (`R + 0x14 = 52`) und zwei auf Musik1 (`53`). Gruppenkennungen sind dagegen 9 und 10; Zähler 1 und 2. Musik2–8 haben Zähler 0. Die Bereiche sind `[142,333)`, `[1,142)` und `[333,506)`; sie belegen zwei Spuren, ohne zeitliche Überlappung (7.3/7.4). | Weitere Musikspuren sind als Definitionen vorhanden, ihre Clip-Kennungen im Korpus nicht belegt. Der vorhandene Mehrspurfall ist ausgewertet. |
| Bild-/Tontrennung | `Test0901`/`Test0902` enthalten eigenständige Video- und Audio-Records desselben Pfads. Beim Verschieben bleibt der Videorecord unverändert; im Audiorecord ändert sich nur der Timeline-Start von 0 auf 48. | Keine explizite Link-ID identifiziert. Die Werte 9/0 bei Video `+0x74`/`+0xC0` kommen auch bei Overlays vor und belegen deshalb keine eindeutige Bild-/Tonverknüpfung (7.6). |
| Kopf-Zeittext gegenüber Clip-Ende | Bei langen MP3-Schnitten bleibt der Kopftext um zwölf nominelle Frames größer. `Audio0602` verschiebt sowohl Clip-Ende als auch Kopfzeit gegenüber `Audio0601` um 60; die Differenz bleibt zwölf. Bei kurzen Bereichen entfällt sie. `Test60p` enthält drei verschiedene Werte: Descriptor 419, Clip-Länge 209 und Kopfzeit 389 (4.3/5.3). | Die Abweichung ist keine bloße Verwechslung von Clip-Länge und absolutem Ende. Ihre Ursache und eine allgemeine Umrechnung bleiben offen; Kopftext und Clip-Ende sind eigenständige gespeicherte Angaben. |
| Quellenpfade | Alle ausgelesenen Quellenpfade sind Laufwerkspfade mit `D:\` beziehungsweise `Z:\`. Der Video-Metadatenbereich enthält zusätzlich eine nullterminierte Kopie desselben Pfads (5.3). | Kein UNC-Pfad im Korpus nachgewiesen. Ob ein Laufwerk extern auf eine Netzwerkfreigabe zeigt, ist dem gespeicherten Pfad nicht zu entnehmen. |
| Medienbibliothek | `Test0101`/`Test0102` enthalten weder Clips noch nachweisbare Quellnamen als ASCII oder UTF-16LE und keinen zusätzlichen CFB-Stream. Erst `Test0103` enthält den Quellenpfad und einen Clip-Record; Streamzuwachs 1246 Bytes (7.6). | Eine eigenständige Bibliothekstabelle ist in dieser Konstellation nicht nachgewiesen. Externe Bibliotheksspeicherung bleibt eine mögliche Erklärung, keine allgemeine Formatfestlegung. |
| Verfügbare Overlay-Spuren | `Test0802` belegt Hauptvideo, Overlay1 und Overlay2 durch je einen gezählten Record mit Clip-Spurkennungen 0, 1 und 2. Die globale Angabe bei `0xAC3` beträgt 3, gegenüber 1 in den übrigen Dateien (7.4). | Die 49 vorhandenen Overlay-Definitionen belegen keine 49 in der Oberfläche erzeugbaren Spuren und keine weiteren beobachteten Clip-Kennungen. |

Die zusätzliche Analyse der Audio-Record-Grenzen erklärt die zuvor unbekannte Differenz von 68 Bytes durch den Eintragszähler bei `E + 0x3E` (7.5). Damit ist die strukturelle Ursache geklärt; die Bedeutung der einzelnen Parameter bleibt außerhalb der gesicherten Schnittfelder.

### 8.2 Löschen des mittleren Clips: Test1001 und Test1002

`Test1001` enthält drei direkt anschließende, ungetrimmte Videoclips auf Hauptvideo. In `Test1002` ist der mittlere Clip gelöscht. Alle Quellen liegen unter `D:\VideoEdit\_ToDo\2010 Hausbau\`; die Pfadlänge beträgt jeweils 44 Bytes. Sämtliche Clip-Spurkennungen und Hauptspur-Lückenfelder betragen 0.

| Datei / Clip | Record-Adresse R | Quelle | Timeline-In | Quell-In | Quellen-/Clip-Länge | Timeline-Out |
|---|---:|---|---:|---:|---:|---:|
| `Test1001`, 1 | `0xAEB` | `MVI_0946.AVI` | 0 | 0 | 105 | 105 |
| `Test1001`, 2 | `0xFC9` | `MVI_0956.AVI` | 105 | 0 | 99 | 204 |
| `Test1001`, 3 | `0x14A7` | `MVI_0962.AVI` | 204 | 0 | 128 | 332 |
| `Test1002`, 1 | `0xAEB` | `MVI_0946.AVI` | 0 | 0 | 105 | 105 |
| `Test1002`, 2 | `0xFC9` | `MVI_0962.AVI` | 105 | 0 | 128 | 233 |

| Struktur | Test1001 | Test1002 |
|---|---|---|
| Hauptspur-Zähler bei `Contents + 0xAE7` | 3 | 2 |
| Contents-Länge | 14456 Bytes | 13210 Bytes |
| Hauptspur-Abschluss `F` | `0x1985` | `0x14A7` |
| Längenbyte des Hauptspur-Namens `F + 0x21` | `0x19A6` | `0x14C8` |
| Kopf-Zeittext | `00:00:11.02` = 332 nominelle Frames | `00:00:07.23` = 233 nominelle Frames |

Der 1246-Byte-Record der mittleren Quelle entfällt vollständig aus dem logischen `Contents`-Stream. Der erste Record bleibt bytegleich. Der vormals dritte Record folgt unmittelbar an seiner Stelle; gegenüber seinem ursprünglichen Inhalt ändert sich ausschließlich der Timeline-Start bei `R + 0x04` von 204 auf 105. Quellbereich, Länge und Spurkennung bleiben erhalten. Der gespeicherte Schnitt schließt damit die entstandene Lücke durch Vorziehen des letzten Clips um 99 Frames.

Nach Entfernung des Bereichs `[0xFC9, 0x14A7)` aus `Test1001` unterscheiden sich die gleich ausgerichteten Streams nur im Kopf-Zeittext, Hauptspur-Zähler, Timeline-Start des verbleibenden letzten Clips und internen Projektnamen. Alle nachfolgenden Gruppen verschieben sich um 1246 Bytes; ihre Inhalte bleiben erhalten. Beide Pfadkopien von `MVI_0956.AVI` entfallen; der Quellenname ist in `Test1002` nicht mehr enthalten.

Für dieses Dateipaar ist somit kein inaktiver Clip-Record oder Löschmarker im logischen Stream nachgewiesen. Der Zähler beschreibt die tatsächlich vorhandene Record-Folge. Die Beobachtung betrifft weder ungenutzte physische CFB-Sektoren noch sämtliche anderen Löschoperationen oder VSP-Versionen. Ein eigener Verkettungszeiger für die verbleibenden Clips ist durch diesen Vergleich nicht erforderlich und weiterhin nicht identifiziert.

### 8.3 Verbleibende Grenzen und Bedarf an weiteren Projektdateien

Aus den untersuchten Schnittfällen ergibt sich derzeit keine zusätzliche konkret benötigte Projektkonstellation. Die neuen Dateien klären den zuvor angefragten Löschfall. Weitere Dateien wären erst dann erforderlich, wenn eine noch offene Bedeutung mit den vorhandenen Zuständen nicht unterscheidbar ist und eine gezielt erzeugbare Variante bekannt ist.

Offen bleiben die allgemeine Umrechnung zwischen Quellendescriptor, Schnittzeitbasis und Kopf-Zeittext, die vollständige Breite der Timing-Slots, nicht belegte Clip-Spurkennungen, eine mögliche Bild-/Ton-Link-ID sowie weitere Metadatenparameter. Für diese Fragen wird weder eine nicht verfügbare Bedienfunktion noch eine besondere Clip-Länge vorausgesetzt.

Die logische Breite der vier Bytes umfassenden Timing-Slots bleibt offen, weil das vierte Byte in den vorhandenen Schnittwerten null ist. Ein Projekt mit mehr als `0xFFFFFF` Frames wird nicht angefordert; es stehen keine entsprechend langen Quellen zur Verfügung. Die offenen Breiten werden als solche dokumentiert.

Tempoänderungen, Transitions und Filter gehören nicht zum Umfang. Das Umbenennen von Spuren ist nach Angabe des Erstellers nicht möglich und wird nicht vorausgesetzt. Weitere Auflösungs-, Container-, Audio-Bittiefen- und Pfadvarianten sind keine aktuellen Anforderungen für die Beschreibung der vorliegenden Schnitte.

Die vorstehenden Aussagen beschreiben das `V25.00`-Korpus und dessen nachgewiesene Schnittkonstellationen. Für `9.00` gelten die gesonderten Strukturen und Einschränkungen in Abschnitt 9. Weitere Versionskennungen bleiben offen.


## 9. VSP 9.00: separates Versionslayout

### 9.1 Geltungsbereich und Nachweisstand

Der separate Parser in `internal/vsp/parser_v9.go` basiert auf dem zuvor analysierten Projekt `Marco_2006_BadKleinkirchheim.VSP`. Diese Datei liegt als Regressionstest unter `internal/vsp/testdata/`. Die nachfolgenden Offsets und Bedingungen beschreiben die implementierte Interpretation; sie wurden bei dieser Dokumentationsaktualisierung nicht erneut am Binärbeleg geprüft. Daher erhalten V9-Feldbedeutungen hier höchstens STRONGLY INFERRED. Parserprüfungen sind keine unabhängigen Formatnachweise und keine allgemeine Definition aller V9-Projekte.

Der bisher dokumentierte Beispielstand nennt 25 fps, 720 × 576 Pixel, 9975 Projektframes, 72 Video- und sechs Audioverwendungen in Video, Voice und Music sowie 75 verschiedene Medienquellen. Diese Zahlen bezeichnen geparste VSP-Verwendungen vor der Ableitung zusätzlicher Kamera-Audioclips durch die CLI. Vier Videoverwendungen besitzen den erkannten `uvColAdj`-Präfix. Andere V9-Konstellationen und die tatsächliche Wiedergabe mit Originalmedien sind nicht validiert.

### 9.2 Versionskennung und Projektkopf

Auch V9 wird aus dem OLE/CFB-Stream `Contents` gelesen. Alle Adressen in diesem Abschnitt beziehen sich auf diesen Stream; Mehrbytezahlen sind Little Endian.

| Contents-Offset | Bytes | Implementierte Interpretation | Status |
|---:|---:|---|---|
| `0x00` | 1 | Länge 4 der Versionskennung | STRONGLY INFERRED |
| `0x01` | 4 | ASCII `9.00`, ohne führendes `V` | STRONGLY INFERRED |
| `0x08` | 11 | Zeittext `HH:MM:SS:FF` oder `HH:MM:SS.FF` | STRONGLY INFERRED |
| `0x3F` | 4 | uint32, Projekt-FPS × 1000 | STRONGLY INFERRED |
| `0x43` | 2 | uint16, Projektbreite | STRONGLY INFERRED |
| `0x45` | 2 | uint16, Projekthöhe | STRONGLY INFERRED |
| `0x5AB` | 8 | Beginn der ersten Spurgruppe | STRONGLY INFERRED |

Die nominelle Zeittext-Umrechnung folgt Abschnitt 4.3 mit auf ganze FPS gerundeter Projekt-Framerate. Fehlender Zeittext oder FPS-Rohwert null werden abgelehnt. Kopf-Dauer und größtes geparstes Clip-Ende werden getrennt aufbewahrt; eine Abweichung wird gemeldet, ohne Schnittwerte umzudeuten. Die internen Projektpfade werden mit derselben ASCII-Pfadsuche wie bei V25 gesucht; die Windows-1252-Decodierung der Medienpfade ist keine allgemeine Decodierung aller Projekttexte.

Die Versionsauswahl liest das Längenbyte und die folgende Kennung, entfernt ein optionales führendes `V` und wählt genau einen Parser für `25.00` oder `9.00`. Ein Fehler löst keinen Versuch mit dem anderen Layout aus. Die versionsspezifischen Parser prüfen ihre jeweils unterstützte konkrete Headerstruktur zusätzlich; V9 erwartet die Bytefolge `04 39 2E 30 30`.

### 9.3 Spurgruppen und Grenzen

Der Parser erwartet genau fünf Gruppen in dieser Reihenfolge:

| Gruppenkennung | Verwendeter Name | Behandlung |
|---:|---|---|
| 0 | Video | Video-Records des Typs 1 |
| 1 | Overlay | Bei Belegung opake Bild-/Overlay-Nutzdaten |
| 2 | Title | Bei Belegung opake Titel-Nutzdaten |
| 3 | Voice | Audio-Records des Typs 2 |
| 4 | Music | Audio-Records des Typs 2 |

Jede Gruppe beginnt bei `T` mit uint32 Gruppenkennung und uint32 Clip-Zähler bei `T + 4`; der erste Record beginnt bei `T + 8`. Die englischen Namen sind Parserzuordnungen, keine hier nachgewiesenen gespeicherten Tracknamen. Leere Gruppen werden durchlaufen, erzeugen aber keinen belegten JSON-Track. Quellenzahl, Recordzahl und belegte Spurzahl sind unterschiedliche Größen.

Nach gezählten unterstützten Records erwartet der Parser einen vier Byte langen Nullwert. Dieser wird als Null-Transitionszähler interpretiert (STRONGLY INFERRED); andere Footer bzw. Transitions werden abgelehnt. Die nächste Gruppe beginnt unmittelbar danach.

Für belegte Overlay-/Titelgruppen wird die nächste Gruppe gesucht: vor ihrer Kennung muss ein Null-Footer liegen. Eine leere Folgegruppe muss auf einen weiteren Null-Footer und die nachfolgende Gruppenkennung passen. Bei einer belegten Folgegruppe werden Mindestgröße, Recordtyp und Spurcode geprüft; der erwartete Typ ist 16 für Title bzw. 2 für Voice. Nur ein eindeutig passender Kandidat wird akzeptiert. Nutzdaten zwischen `T + 8` und dem Footer bleiben opak; ihre internen Recordgrenzen sind UNKNOWN / OPEN. Fehlende oder mehrdeutige Grenzen sind Fehler. Erhaltene Payloads werden in JSON als base64 unter `raw.unsupportedTrackGroups` abgelegt und mit `W_UNSUPPORTED_TRACK_GROUP` aus XML ausgelassen.

### 9.4 Clip-Kopf und Medienpfade

`R` bezeichnet den Recordanfang, `P` die Adresse des Pfadlängenbytes und `E = P + 1 + pathLength` das exklusive Pfadende.

| Relativ zu R | Bytes | Implementierte Interpretation | Status |
|---:|---:|---|---|
| `0x00` | 4 | uint32 Recordtyp: 1 Video, 2 Audio | STRONGLY INFERRED |
| `0x04` | 4 | uint32 Timeline-In in Frames | STRONGLY INFERRED |
| `0x08` | 4 | uint32 Source-In in Frames | STRONGLY INFERRED |
| `0x0C` | 4 | uint32 ungetrimmte Quelldauer | STRONGLY INFERRED |
| `0x10` | 4 | uint32 verwendete Clip-Länge | STRONGLY INFERRED |
| `0x14` | 4 | uint32 Spurcode, muss zur Gruppe passen | STRONGLY INFERRED |
| `0x78` | 4 | uint32 Effekt-Präfixindikator | STRONGLY INFERRED |
| `0x115` | variabel | Pfadlängenbyte und Medienpfad ohne Effekt-Präfix | STRONGLY INFERRED |

V9 liest diese Timing-Slots vollständig als uint32. Die V25-Beschränkung auf 24 auswertbare Bits wird nicht übernommen. Source-Out und Timeline-Out werden jeweils als In plus Länge berechnet. Länge null und Quellbereiche über der gespeicherten Quelldauer werden abgelehnt. Die JSON-Konfidenz `verified` bezeichnet die Akzeptanz durch die aktuellen Parserregeln; sie erhöht nicht den binären Nachweisstatus und bestätigt keine Wiedergabe.

Medienpfade sind mit einem uint8-Längenbyte versehen und werden als Windows-1252 decodiert. Die Pfadprüfung akzeptiert Windows-Laufwerkspfade und UNC-Pfade. Wiederholte Pfade werden ohne Beachtung der Groß-/Kleinschreibung zu einer Medienquelle zusammengeführt. Medienarten werden aus Recordtyp und Spurgruppe bestimmt; Audio-Paketraten und Dateiendungen definieren keine Projekt-FPS.

### 9.5 Variable Recordlängen und Effekt-Präfix

| Recordart | Zähleradresse | Beginn der gezählten Einträge | Eintragsgröße | Nachlauf |
|---|---|---|---:|---:|
| Video | `E + 0x48` | `E + 0x4C` | `0x24` Bytes | `0x10` Bytes |
| Audio | `E + 0x3E` | `E + 0x42` | `0x24` Bytes | `0x0C` Bytes |

Mit uint32-Zähler `K` ergibt sich das exklusive Recordende:

```text
Video: E + 0x4C + K × 0x24 + 0x10
Audio: E + 0x42 + K × 0x24 + 0x0C
```

Die Interpretation der gezählten Bereiche als Keyframe-Einträge ist STRONGLY INFERRED. Die Anzahl wird als `keyframeEntryCount` erhalten; ihre Parameter und Automation werden nicht rekonstruiert. Die V25-Audioeintragsgröße `0x44` und dessen Nachlauf dürfen nicht übernommen werden.

Beim unterstützten Video-Effekt-Präfix steht bei `R + 0x78` der Wert 1 und bei `R + 0x90` die Bytefolge `0E` gefolgt von ASCII `Ulead uvColAdj`. Der Parser verschiebt `P` um `0x277` Bytes, also von `R + 0x115` auf `R + 0x38C`. Andere nichtnull Präfixindikatoren bzw. abweichende Signaturen werden abgelehnt. Die vollständige Effektstruktur ist UNKNOWN / OPEN; die Signaturprüfung validiert keine Effektparameter. Die Bytes von `R` bis einschließlich Pfadlängenbyte werden unter `clip.rawFields.effectPrefixRaw` erhalten, der Effekt selbst mit `W_UNEXPORTED_EFFECT` aus XML ausgelassen. Schnitt und Medienreferenz bleiben bestehen.

### 9.6 Audio-Descriptor und offene Grenzen

Audio-Records verwenden relativ zu `E` dieselben ausgelesenen Positionen für Kanalzahl, Samplingrate, PCM-Byte-Rate und Bittiefe wie Abschnitt 6:

| Relativ zu E | Bytes | Implementierte Interpretation |
|---:|---:|---|
| `0x1E` | 2 | uint16 Kanäle |
| `0x20` | 4 | uint32 Samplingrate in Hz |
| `0x24` | 4 | uint32 dekodierte PCM-Bytes/s |
| `0x2A` | 2 | uint16 Bits pro Sample |

Die Bedeutungen sind STRONGLY INFERRED. Bei V9 wird `E + 0x28` nicht als dekodiertes PCM-Block-Alignment übernommen. Stattdessen wird `blockAlign = channels × bitsPerSample / 8` berechnet. Akzeptiert werden 1–8 Kanäle, 8000–384000 Hz und durch acht teilbare Bittiefen von 8–64 Bit, wenn `pcmByteRate = sampleRate × blockAlign` gilt. Bei unplausiblen Werten bleibt der optionale Descriptor leer. Eine komprimierte Quell-Bitrate wird nicht abgeleitet.

Video-Quellendescriptoren werden in V9 nicht decodiert. Der Parser nimmt Quellton für jedes Videomedium an (`hasAudio: true`), ohne Kanäle und Samplingrate zu kennen. Dies ist eine Implementierungsannahme, kein nachgewiesenes Audio-Flag des Formats. Die CLI leitet daraus Kamera-Audioclips ab; der XML-Exporter verwendet stattdessen genau ein Quellaudioelement je Video und lässt separate Kamera-Audiorecords aus. Mute-Zustände und explizite Bild-/Ton-Links sind für V9 nicht rekonstruiert.

Transitions, weitere Effektvarianten, Keyframe-Automation und die internen Overlay-/Titelstrukturen bleiben UNKNOWN / OPEN. Ein erfolgreicher Export, auch unter `--strict`, bestätigt weder vollständige V9-Unterstützung noch korrekte Ziel-NLE-Spurzuordnung oder Wiedergabe.

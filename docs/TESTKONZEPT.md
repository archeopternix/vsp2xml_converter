# Testkonzept für das Parsen von VSP-Dateien

## Ziel und Umfang

Die Parser für VSP `V25.00` und `9.00` sollen ohne mitgelieferte Original-VSPs und ohne Originalmedien reproduzierbar geprüft werden. Grundlage sind synthetische Binärstrukturen und unabhängig festgelegte erwartete Ergebnisse.

Die Tests sichern die dokumentierten Layouts und das aktuelle Parserverhalten ab. Sie beweisen keine allgemeine Kompatibilität mit unbekannten VSP-Projekten oder korrekte Wiedergabe in einer Ziel-NLE. XML-Export und NLE-Import sind nicht Gegenstand dieses Konzepts.

Dieses Dokument beschreibt die geplanten Tests; es legt keinen Testcode an und veranlasst noch nicht das Entfernen vorhandener VSP-Beispiele.

## 1. Synthetische Contents-Streams

Die meisten Tests setzen direkt an den vorhandenen internen Funktionen `parse` für V25 und `parseV9` für V9 an. Beide erhalten bereits den Inhalt des OLE/CFB-Streams `Contents` als Bytefolge. Dadurch lassen sich Formatinterpretation und Containerverarbeitung getrennt prüfen, ohne die produktiven APIs zu verändern.

Wenige kleine Hilfsfunktionen in den jeweiligen `_test.go`-Dateien erzeugen:

- versionsspezifische Projektköpfe,
- leere und belegte Spurgruppen,
- Video- und Audio-Records mit variablen Pfadlängen und Eintragszahlen,
- die konkret unterstützten Effekt-Präfixe und opaken Gruppen.

Die synthetischen Daten verwenden neutrale Pfade wie `C:\Media\clip.avi`. Es werden keine privaten Originalpfade oder Medieninhalte übernommen. Auch leere Gruppen und Footer werden entsprechend dem jeweiligen Layout aufgebaut.

Die Hilfsfunktionen schreiben ausschließlich die benötigten Binärstrukturen. Sie verwenden keine produktiven Parserfunktionen zur Berechnung erwarteter Ergebnisse. Schnittwerte, Spurzuordnungen und Metadaten stehen als unabhängige Konstanten in den Testfällen. Ein allgemeines Fixture-Framework, zusätzliche Interfaces und neue Package-Hierarchien sind nicht erforderlich.

## 2. Fachliche Testfälle

| Bereich | Fälle und erwartete Eigenschaften |
|---|---|
| Projektkopf | Versionskennung, rationale Projekt-FPS, Auflösung, beide Zeitcode-Schreibweisen, nominelle Framezählung, interner Projektname und Dateinamen-Fallback |
| Schnittwerte | Ungetrimmter Clip, Anfang und Ende einzeln oder gemeinsam getrimmt, verschobener Clip, mehrere aufeinanderfolgende Clips und Timeline-Lücken |
| Spuren | Leere Gruppen erzeugen keine belegten Tracks; belegte Video- und Audio-Gruppen behalten ihre Zuordnung und unabhängigen Timelinepositionen |
| Quellen | Wiederverwendete Pfade teilen eine Medienquelle; Groß-/Kleinschreibung wird entsprechend dem aktuellen Parserverhalten behandelt; Quellenzahl und Clipzahl bleiben unterscheidbar |
| Audio | Plausible und unplausible Descriptoren, Kanäle, Samplingrate, Bittiefe, PCM-Byte-Rate und Block-Alignment; komprimierte Bitrate bleibt unbekannt |
| Zeitbasis | Projekt-FPS bleiben unabhängig von Videoquell-FPS, Audio-Samplingrate und Audio-Paketrate; abweichende Kopf-Dauer führt zu einer Warnung statt automatischer Skalierung |
| Diagnosen | Erwartete Warncodes, Konfidenz und relevante Rohfelder; keine unbeabsichtigten Warnungen für gültige Minimalfälle |

Für Schnittwerte werden insbesondere die Beziehungen `sourceOut = sourceIn + duration` und `timelineOut = timelineIn + duration` geprüft. Ein leerer gültiger V25-Stream soll leere Medien-, Track- und Clip-Arrays erzeugen.

### V25-spezifische Fälle

- Traversierung der 61 Spurgruppen einschließlich leerer Gruppen.
- Variable Pfadlängen sowie Audioeintragszahlen mit 68 Byte großen Einträgen.
- 24-Bit-Schnittwerte und Erhalt der vollständigen 32-Bit-Timing-Slots.
- Nichtnull oberes Timing-Byte erzeugt `W_UNKNOWN_TIMING_WIDTH` und Candidate-Konfidenz.
- Der unterstützte `DeShAkE`-Präfix bleibt als Rohdaten erhalten; Clip und Folgerecord behalten ihre korrekten Grenzen und Positionen.
- Eine eindeutig begrenzte Titelgruppe bleibt als opake Nutzlast erhalten, ohne spätere Records zu verschieben.
- Der gespeicherte Modus 9 deaktiviert Quellaudio nur bei der unterstützten eindeutigen Paarung von Video und getrenntem Audio mit gleicher Quelle und gleichem Quellbereich.

### V9-spezifische Fälle

- Traversierung der fünf Gruppen Video, Overlay, Title, Voice und Music.
- Windows-1252-Medienpfade einschließlich Zeichen aus dem Bereich `0x80`–`0x9F`.
- Vollständige uint32-Timingwerte; ein Wert über `0xFFFFFF` wird ohne V25-Trunkierung gelesen.
- Variable Anzahlen 36 Byte großer Einträge und die unterschiedlichen Video-/Audio-Nachläufe.
- Der unterstützte `uvColAdj`-Präfix bleibt als Rohdaten erhalten und verschiebt die Pfadposition entsprechend dem implementierten Layout.
- Eindeutig begrenzte Overlay-/Titelgruppen bleiben opak erhalten.
- Audio-Block-Alignment wird aus Kanälen und Bittiefe berechnet; die PCM-Byte-Rate wird plausibilisiert.
- Videomedien erhalten entsprechend der aktuellen Implementierungsannahme `hasAudio: true`; daraus folgt kein Nachweis eines Audio-Flags im V9-Format.

## 3. Abgeleitetes Kamera-Audio separat prüfen

`project.Document.SeparateCameraAudio` wird mit kleinen, direkt aufgebauten Projektmodellen geprüft. Diese Fälle benötigen keine Binärstrukturen.

- Abgeleitete Audioclips übernehmen Medienreferenz, Quellbereich und Timelineposition des Videos.
- Deaktiviertes Quellaudio und passendes bereits getrenntes Audio verhindern zusätzliche Ableitungen.
- Wiederholte Aufrufe erzeugen keine weiteren Duplikate.
- `derivedFromClipId` verweist auf das zugehörige Video.
- Bestehende Clip-IDs bleiben erhalten; Trackindizes und Clipreferenzen bleiben nach der Anordnung konsistent.
- Abgeleitete Audiotracks und Audioclips folgen ihren zugehörigen Videotracks beziehungsweise Videoclips.

## 4. Fehlerfälle durch gezielte Änderungen

Negativfälle gehen von einer gültigen synthetischen Struktur aus und verändern möglichst genau eine Eigenschaft. So bleibt nachvollziehbar, welche Prüfung einen Fehler oder eine Warnung auslösen soll.

| Änderung | Erwartung |
|---|---|
| Header oder Record abschneiden | Fehler ohne Panic |
| Ungültiger Projekt-FPS-Rohwert | Fehler |
| Falsche Gruppenkennung oder nicht unterstützter Recordtyp | Fehler |
| Pfadlänge überschreitet den Stream | Fehler |
| Eintragszähler führt über das Streamende | Fehler ohne Überlauf oder Panic |
| Unbekannter Effekt-Präfix | Fehler für ein gezielt nicht unterstütztes Layout |
| Nicht unterstützter Footer beziehungsweise V9-Transitionszähler | Fehler |
| Grenze einer opaken Gruppe fehlt oder passt mehrfach | Fehler statt Wahl eines beliebigen Kandidaten |
| V9-Clipdauer null oder Quellbereich über Quelldauer | Fehler |
| Unplausibler Audio-Descriptor bei sonst gültigem Record | Optionaler Descriptor bleibt leer |
| Kopf-Dauer und geparstes Timeline-Ende unterscheiden sich | `W_DURATION_MISMATCH`, beide Werte bleiben erhalten |

Tests vergleichen strukturierte Ergebnisse und Warncodes. Bei Fehlern genügt in der Regel die Fehlerexistenz oder ein stabiler aussagekräftiger Teil der Meldung. Vollständige Meldungstexte werden nur verglichen, wenn ihre genaue Form ausdrücklich Teil des Vertrags ist.

## 5. CFB-Container und Versionsauswahl

Wenige synthetische CFB-Container mit bekanntem `Contents`-Stream prüfen die Dateiebene unabhängig von den fachlichen Parserfällen. Container-Hilfsfunktionen bleiben klein und auf die tatsächlich benötigten Strukturen begrenzt.

Zu prüfen sind:

- Extraktion eines bekannten Streams und Erhalt seiner Bytes.
- Ablehnung ungültiger Signaturen, fehlender Streams und ausgewählter beschädigter Verzeichnis- oder Sektorketten.
- Erkennung der Version über das Längenbyte und die gespeicherte Kennung.
- Auswahl des richtigen Parsers für `25.00` und `9.00`.
- Ablehnung unbekannter Versionskennungen.
- Kein Versuch mit einem anderen Parser nach einem Fehler des ausgewählten Parsers. Die Fehlermeldung muss weiterhin zum ausgewählten Layout gehören.

Dateien für `GetVSPVersion` und `ParseVersionedFile` werden ausschließlich unter `t.TempDir()` erzeugt. Diese Tests benötigen weder eingecheckte Containerdateien noch externe Programme.

## 6. Unabhängige Referenzwerte und Ablösung der Originaldateien

Vor einer späteren Entfernung der echten V25-Beispiele werden deren bekannte Ergebnisse einmalig anhand der bisherigen Formatnachweise und ausgewählter Parserausgaben abgeglichen. Relevante Werte werden als kleine anonymisierte Referenztabellen beziehungsweise feste Erwartungen in den Tests erhalten:

- Projekt-FPS und nominelle Dauer,
- Quellbereiche und Timelinepositionen,
- Wiederverwendung von Quellen und belegte Spurzuordnungen,
- ausgewählte Audio-Metadaten,
- erwartete Warncodes sowie erhaltene Effekt-/Titel-Nutzlasten in neutraler synthetischer Form.

Die ursprünglichen 35 Dateien müssen nicht einzeln nachgebaut werden. Entscheidend ist, dass ihre unterschiedlichen nachgewiesenen Schnitt- und Strukturvarianten repräsentiert sind. Die Zuordnung der Varianten zu den Testfällen wird bei der Umsetzung festgehalten.

Parserausgaben dürfen nicht ungeprüft als Wahrheit übernommen werden. Insbesondere werden Erwartungswerte später nicht automatisch vom Parser neu erzeugt. Eine Abweichung erfordert die Prüfung der Formatnachweise und der jeweiligen Interpretation.

Die V9-Belegdatei ist derzeit nicht im Repository enthalten. Synthetische V9-Fälle sichern deshalb zunächst die dokumentierte Implementierungsinterpretation ab. Eine unabhängige Bestätigung der Feldbedeutungen bleibt offen, bis ein geeigneter Binärbeleg wieder verfügbar ist.

Die Original-VSPs können als verpflichtende Testabhängigkeit entfallen, sobald alle vorgesehenen Varianten synthetisch abgedeckt und die Referenzwerte abgeglichen sind. Das Löschen der Dateien ist ein gesonderter Umsetzungsschritt.

## 7. Schlanke Umsetzung und Ausführung

Die Tests liegen bei den vorhandenen Packages, beispielsweise in:

```text
internal/cfb/reader_test.go
internal/vsp/parser_test.go
internal/vsp/parser_v9_test.go
internal/vsp/version_test.go
internal/project/model_test.go
```

Gemeinsame Hilfsfunktionen innerhalb eines Packages werden nur angelegt, wenn mehrere Fälle sie benötigen. Einfache tabellengesteuerte Tests reichen für verwandte Varianten. Es werden keine produktiven Abstraktionen nur für Tests eingeführt.

Ausführung nach Implementierung:

```bash
go test ./...
```

Voraussetzung ist die Go-Version aus `go.mod`. Original-VSPs, Originalmedien, Netzwerkzugriff, ffprobe und ein installiertes Schnittprogramm sind für diese Tests nicht erforderlich.

## 8. Abnahmekriterien

- Die Tests bestehen auch dann, wenn das Verzeichnis mit den ursprünglichen VSP-Beispielen nicht vorhanden ist.
- Beide unterstützten Versionslayouts haben gültige Minimalfälle, repräsentative Schnittvarianten und gezielte Fehlerfälle.
- Erwartungswerte sind unabhängig vom produktiven Parser festgelegt und auf dokumentierte Nachweise oder ausdrücklich gekennzeichnete Implementierungsannahmen zurückführbar.
- Variable Recordlängen, opake Gruppen und Effekt-Präfixe beschädigen die Traversierung nachfolgender Records nicht.
- Die vorgesehenen beschädigten Eingaben führen zu nachvollziehbaren Fehlern oder Warnungen und lösen keine Panic aus.
- Die Versionsauswahl fällt nach einem Parserfehler nicht auf ein anderes Layout zurück.
- Bestehende öffentliche APIs und produktives Verhalten werden durch die Testeinführung nicht verändert.
- Die Testausführung hinterlässt keine erzeugten Dateien im Projektverzeichnis.

Ein Coverage-Prozentsatz allein ist kein Abnahmekriterium. Maßgeblich sind die abgedeckten Formatvarianten, unabhängige Erwartungen und die ausdrücklich dokumentierten verbleibenden Grenzen.

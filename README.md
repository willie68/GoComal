# GoComal

Die Bedienung steht in [doc/benutzer.md](doc/benutzer.md). The English handbook is [doc/manual.md](doc/manual.md).

At first GoComal is a Comal implementation in GO Language. 
It's been made only for educational reasons.

The idea behind it, is to learn how to do a Comal Interpreter in a very basic language, because the second step is doing a comal interpreter in 6502 Assembly Language for my W6502SBC. 

And now i switch to german language! :-)

Ein paar Ideen für den Comal Interpreter, völlig unsortiert, was mein Hirn so ausspuckt.

- Der Interpreter erkennt an dem 1. Token einer Zeile, ob er Sie direkt ausführen oder speichern muss. Steht da eine Zahl im Bereich von 1-9999 wird die Zeile gespeichert. 

- Format einer Eingabe-Zeile

  - interaktiv: [Statement]{; Statement} // comment
  - persistent: #### [Statement]{; Statement} // comment, 
    max 255 Zeichen, 

- Datenstruktur für Ablage in Speicher

  \# : next Statement

  \#\# : Zeilennummer

  {#} : 0 <= x < 128: Token 

  ​		x= 128: Nullterminierter String mit nicht interpretierten Statements.

  ​		x= 129: nullterminierter Kommentar

- Benutze Pages

  - Page 0: ZP im Bereich $80... für verschiedenen Systemweite Variablen
  - Page 1: CPU Stack: tabu
  - Page 2: Eingabebuffer, 
  - Page 3: Interaktiver Bereich
  - Page 4: Beginn des Programmspeichers
  - Page 127: Programmstack, wächst nach unten 

- Zunächst einmal nur Comal-80 Umfang, evtl. später OpenComal Unterstützung

- Die Struktur ist sehr stark an die Version für den 6502 Assembler angelehnt.

## Release

Neue Versionen erscheinen auf GitHub, sobald ein Tag `v*` gepusht wird. Das erledigt GoReleaser in `.github/workflows/release.yml` mit der Konfiguration `.goreleaser.yaml`. Gebaut wird `gocomal` für Windows, Linux und macOS (amd64). Die Versionsnummer kommt aus dem Tag und steht nach dem Banner (`Version v0.1.0`). Ohne Release-Build steht dort `dev`.

```bash
git tag v0.1.0
git push origin v0.1.0
```

# Technische Spezifikation

## Allgemein

In dieser Datei werden die technischen Details der Berechnung und Prüfung der Signaturen beschrieben.
Im ersten Teil werden die kryptografischen Grundlagen erläutert.
Im zweiten Teil werden die einzelnen Berechnungsschritte spezifiziert.

## Kryptografische Grundlagen

Dieses System arbeitet mit digitalen Signaturen.
Folgende Schritte werden zur Erstellung einer digitalen Signatur benötigt:

1. Ein kryptografisch sicheres [Hash-Verfahrens](https://de.wikipedia.org/wiki/Kryptographische_Hashfunktion).
2. Ein [asymmetrischen Verschlüsselungsverfahrens](https://de.wikipedia.org/wiki/Asymmetrisches_Kryptosystem) wie [RSA](https://de.wikipedia.org/wiki/RSA-Kryptosystem) oder [elliptische Kurven](https://de.wikipedia.org/wiki/Elliptic_Curve_Cryptography).

### Signatur

Für die Erstellung einer Signatur wird zuerst mit einem krytographisch sicheren Hash-Verfahren eine kryptographisch sichere [Prüfsumme](https://de.wikipedia.org/wiki/Pr%C3%BCfsumme) über die zu signierenden Daten ermittelt.
Dieser kryptographisch sichere Hash-Wert wird dann mit dem **privaten** - also geheimen - Schlüssel eines asymmetrischen Verschlüsselungsverfahren verschlüsselt.
Dieser so verschlüsselte Hash_Wert ist die digitale Signatur.

Bei einem asymmetrischen Verschlüsselungsverfahren gibt es ein Schlüsselpaar aus einem privaten und einem öffentlichen Schlüssel.
Dabei gelten die folgenden Regeln bzgl. der Ver- und Entschlüsselung:

- Was mit dem **öffentlichen** Schlüssel __verschlüsselt__ wird, kann nur mit dem **privaten** Schlüssel __entschlüsselt__ werden.
- Was mit dem **privaten** Schlüssel __verschlüsselt__ wird, kann nur mit dem **öffentlichen** Schlüssel __entschlüsselt__ werden.

D.h., dass alles, was mit dem **einen** Schlüssel verschlüsselt wird, immer nur mit dem **anderen** Schlüssel des Schlüsselpaars entschlüsselt werden kann.

Wie der Name bereits sagt, ist der öffentliche Schlüssel bekannt und wird nicht geheim gehalten.
Der private Schlüssel muss geheim gehalten werden.

Für die Signatur wird der ermittelte Hash-Wert mit dem **privaten** - also geheimen - Schlüssel des Erstellers verschlüsselt.
Der so verschlüsselte Hash-Wert stellt die digitale Signatur dar.

### Verifizierung

Zur Verifizierung berechnet der Verifizierer als erstes den Hash-Wert der empfangenen Daten mit demselben Hash-Verfahren, dass auch der Unterschreibende der Daten benutzt hat.
Dann entschlüsselt er die digitale Signatur mit dem **öffentlichen** - also bekannten - Schlüssel des Unterschreibenden.
Der entschlüsselte Hash-Wert mit dann mit dem lokal erzeugten Hash-Wert verglichen.
Stimmen die beiden Hash-Werte überein, ist die digitale Signatur gültig, andernfalls nicht.

### Bedeutung

Wenn die Verifizierung gelingt, ist sichergestellt, dass der Ersteller der Signatur den zum öffentlichen Schlüssel passenden privaten Schlüssel benutzt hat.

Die Sicherheit dieses Verfahrens ruht auf zwei Säulen:

1. Das Hash-Verfahren stellt sicher, dass ein Angreifer die Daten nicht so verändern kann, dass mit den veränderten Daten derselbe Hash-Wert entsteht.
2. Das Verschlüsselungsverfahren stellt sicher, dass aus der Kenntnis des öffentlichen Schlüssels nicht auf den Wert des privaten Schlüssels geschlossen werden kann.

### Ausgewählte Verfahren

Für die Berechnung des Hash-Wertes wird das Verfahren SHA-3-512 benutzt, also [SHA-3](https://de.wikipedia.org/wiki/SHA-3) mit einer Hash-Länge von 512 Bit (64 Byte).
Dieses Verfahren wurde vom [NIST](https://www.nist.gov/) standardisiert und ist das zurzeit sicherste Hash-Verfahren mit einer sehr langen und damit noch auf lange Sicht sicheren Länge des Hash-Wertes.

Als Signaturverfahren werden [ML-DSA-65](https://csrc.nist.gov/pubs/fips/204/final), [Ed25519](https://de.wikipedia.org/wiki/Curve25519#Ed25519_und_weitere_Kurven) und [ECDSA](https://de.wikipedia.org/wiki/Elliptic_Curve_DSA) mit der Kurve [P-521](https://nvlpubs.nist.gov/nistpubs/SpecialPublications/NIST.SP.800-186.pdf) verwendet.
ML-DSA-65 ist der Standard.

ML-DSA (Module-Lattice-Based Digital Signature Algorithm) ist ein vom NIST in [FIPS 204](https://csrc.nist.gov/pubs/fips/204/final) standardisiertes Signaturverfahren.
Es gilt als sicher gegen Angriffe durch klassische Computer und durch Quantencomputer.
Es wird der Parametersatz ML-DSA-65 verwendet, der die Sicherheitskategorie 3 hat und einen guten Kompromiss zwischen Sicherheit und Größe bietet.
Allerdings sind ML-DSA-65-Signaturen 40-Mal länger, als Ed25519-Signaturen und 20-Mal länger, als ECDSA-P521-Signaturen.

Ed25519 und ECDSA benutzen elliptische Kurven als asymmetrisches Verschlüsselungsverfahren.
Elliptische Kurven sind mit einer Schlüssellänge von 256 sind nach dem derzeitigen Stand nicht so sicher, wie gedacht und sollten nicht mehr benutzt werden. Ed25519 sollte daher nicht mehr benutzt werden. ECDSA mit der Kurve P521 ist weiterhin als sicher anzusehen.
Theoretisch sind Verfahren mit elliptischen Kurven durch Quantencomputer angreifbar.
Zur Zeit gibt es keine entsprechend leistungsfähigen Quantencomputer und es ist nicht klar wann und ob es sie geben wird.

## Berechnungen

Im folgenden Abschnitt wird beschrieben, wie die einzelnen Berechnungen durchgeführt werden.

Wann immer der Inhalt von Bytes angegeben ist, werden diese in der hexadezimalen Schreibweise angegeben.

Zwei Werte werden dabei mehrmals benutzt, so dass diese hier im Vorfeld beschrieben werden:

### Zähler variabler Länge

Für die Berechnung werden Zähler oder Längen benutzt.
Deren Werte werden immer mit so vielen Bytes benutzt, wie nötig sind und nicht mehr.
Die Bytes werden im sogenannten [Big-Endian](https://de.wikipedia.org/wiki/Byte-Reihenfolge#Big-Endian-Format)-Format angegeben.

Zur Erläuterung hier ein paar Beispiele für Werte mit ihrer Kodierung in variabler Länge:

|     Wert | Kodierung (hexadezimal) |
|---------:|-------------------------|
|      `0` | `00`                    |
|      `1` | `01`                    |
|    `255` | `ff`                    |
|    `300` | `01 2c`                 |
|  `65432` | `ff 98`                 |
| `100000` | `01 86 a0`              |

### Kontext-Schlüssel

Die Signaturen benötigen eine "Kontext-Id".
Diese Kontext-Id fließt in die Hash-Berechnung jeder Datei ein.
Allerdings wird die Kontext-Id vom Aufrufer gesteuert, so dass es einem Angreifer möglich wäre durch eine manipulierte Kontext-Id die Signaturverfahren anzugreifen[^1].
Um solche Angriffe zu verhindern, wird aus der Kontext-Id ein Kontext-Schlüssel berechnet.
Dieser Kontext-Schlüssel fließt dann in die Hash-Berechnungen der Dateien ein, nicht die Kontext-Id selbst.

[^1]: Es sind zur Zeit keine solchen Angriffe bekannt.

Der Kontext-Schlüssel wird folgendermaßen aus der Kontext-Id berechnet:

1. Die Zeichen der `Kontext-Id` werden in [`UTF-8`](https://de.wikipedia.org/wiki/UTF-8) kodiert.
2. An die so entstandene Byte-Folge wird die Länge in der Darstellung mit variable Länge angehängt, was im Folgenden als "erweiterter Kontext-Id" bezeichnet wird.
3. Die Byte-Folge der erweiterten Kontext-Id wird herumgedreht und daraus der SHA-3-256-Wert berechnet.
4. Aus diesem Hash-Wert mit einer Länge von 32 Byte wird mit den folgenden Werten ein 64-Byte-langer Schlüssel konstruiert:
  - Konstante Byte-Folge `6f 00 11 21 3d 31 c2 3b c3 69 ab 0b 6d 8e 42 35`.
  - Der eben berechnete Hash-Wert.
  - Konstante Byte-Folge `30 2d 15 d7 37 d5 b1 df 45 ee 30 bc e0 0b 89 cc`.
5. Dieser Schlüssel mit einer Länge von 64 Byte dient als Schlüssel für ein [HMAC](https://de.wikipedia.org/wiki/HMAC)-[SHA-3](https://de.wikipedia.org/wiki/SHA-3)-512-Verfahren genutzt.
6. Es wird der HMAC-Wert der Kontext-Id mit dem so konstruierten Schlüssel berechnet.
7. Aus dem so erzeugte 64 byte langen HMAC-Wert wird mit den folgenden Werten ein Padding erzeugt:
  - Die ersten 32 Bytes des HMAC-Wertes.
  - Die erweiterte Kontext-Id.
  - Die letzten 32 Bytes des HMAC-Wertes.

Der so errechnete Schlüssel wird bei der Berechnung aller Hash-Werte von Dateien in der folgeden Weise benutzt.
  - Zuerst wird die erste Hälfte des Schlüssels in den Hash-Wert eingespeist.
  - Dann werden alle Daten der Datei in den Hash-Wert eingespeist.
  - Am Schluss wird die zweite Hälfte des Schlüssels in den Hash-Wert eingespeist.
  - Bei einer ungeraden Schlüssellänge ist die erste Hälfte des Schlüssels um ein Byte kürzer, als die zweite Hälfte.

Ein Beispiel zeigt diese Berechnungsvorschrift an konkreten Werten:

- Die Kontext-Id lautet `Überführung`.
- Schritt 1: Die Byte-Folge der Kontext-Id lautet in der UTF-8-Kodierung `c3 9c 62 65 72 66 c3 bc 68 72 75 6e 67` und hat die Länge 13 (`0d`).
- Schritt 2: Die erweiterte Kontex-Id hat damit den Wert`c3 9c 62 65 72 66 c3 bc 68 72 75 6e 67 0d`.
- Schritt 3: Der SHA-3-256-Wert der herumgedrehten erweiterten Kontext-Id (`0d 67 6e 75 72 68 bc c3 66 72 65 62 9c c3`) wird berechnet und ergibt `86 3a fd 35 1e 70 d5 07 76 93 b5 73 6f 9b 7f 7e 8b ec a2 13 b1 56 a6 f5 91 6e 35 83 84 9a 17 ff`.
- Schritt 4: Damit wird der folgende HMAC-Schlüssel konstruiert: `6f 00 11 21 3d 31 c2 3b c3 69 ab 0b 6d 8e 42 35 | 86 3a fd 35 1e 70 d5 07 76 93 b5 73 6f 9b 7f 7e 8b ec a2 13 b1 56 a6 f5 91 6e 35 83 84 9a 17 ff | 30 2d 15 d7 37 d5 b1 df 45 ee 30 bc e0 0b 89 cc` (die `|`-Zeichen zeigen die Grenzen zwischen den einzelnen Teilen der Konstruktion an und gehören nicht zu den Byte-Werten der Konstruktion).
- Steps 5 and 6: Dieser so konstruierte Schlüssel wird benutzt, um den SHA-3-512-HMAC-Wert der Kontext-Id (`c3 9c 62 65 72 66 c3 bc 68 72 75 6e 67`) zu berechnen und ergibt `8c 25 5a 6c 5a 75 d2 ab bc 34 c7 2f 38 a8 da db 7b 39 97 47 b1 9e 3e e8 d3 9a f9 cf 83 9a 39 03 ad 02 d1 0f 9a 8d ae 22 6d 23 14 07 5e bc 81 c7 d3 eb 4c 71 a8 92 e7 c9 a5 6a 86 82 e4 fe f9 e7`.
- Schritt 7:Der Kontext-Schlüssel wird nun aus den ersten 32 Byte dieses HMAC-Wertes, der erweiterten Kontext-id und den letzten 32 Byte dieses HMAC-Wertes gebildet: `8c 25 5a 6c 5a 75 d2 ab bc 34 c7 2f 38 a8 da db 7b 39 97 47 b1 9e 3e e8 d3 9a f9 cf 83 9a 39 03 | c3 9c 62 65 72 66 c3 bc 68 72 75 6e 67 0d | ad 02 d1 0f 9a 8d ae 22 6d 23 14 07 5e bc 81 c7 d3 eb 4c 71 a8 92 e7 c9 a5 6a 86 82 e4 fe f9 e7` (die `|`-Zeichen zeigen die Grenzen zwischen den einzelnen Teilen der Konstruktion an und gehören nicht zu den Byte-Werten der Konstruktion).

Damit ist die Kontext-Id `Überführung` in den Kontext-Schlüssel `8c 25 5a 6c 5a 75 d2 ab bc 34 c7 2f 38 a8 da db 7b 39 97 47 b1 9e 3e e8 d3 9a f9 cf 83 9a 39 03 c3 9c 62 65 72 66 c3 bc 68 72 75 6e 67 0d ad 02 d1 0f 9a 8d ae 22 6d 23 14 07 5e bc 81 c7 d3 eb 4c 71 a8 92 e7 c9 a5 6a 86 82 e4 fe f9 e7` überführt worden.

In den folgenden Hash-Berechnungen wird am Anfang immer die Bytefolge `8c 25 5a 6c 5a 75 d2 ab bc 34 c7 2f 38 a8 da db 7b 39 97 47 b1 9e 3e e8 d3 9a f9 cf 83 9a 39 03 c3 9c 62 65 72 66 c3` und am Ende immer die Bytefolge `bc 68 72 75 6e 67 0d ad 02 d1 0f 9a 8d ae 22 6d 23 14 07 5e bc 81 c7 d3 eb 4c 71 a8 92 e7 c9 a5 6a 86 82 e4 fe f9 e7` eingespeist.

## Hash-Werte der Dateien

Die Hash-Werte der Dateien werden berechnet, indem die folgenden Werte in folgender Reihenfolge an den Hash-Algorithmus [SHA-3-512](https://de.wikipedia.org/wiki/SHA-3) übergeben werden:

1. Erste Hälfte des Kontext-Schlüssels
2. Bytes des Dateiinhaltes
3. Länge der Datei mit variabler Länge
4. Zweite Hälfte des Kontext_Schlüssels

Danach wird der Hash-Wert ausgelesen.
In Format `2` wird er als Eintrag der Datei im Feld `fileHashes` gespeichert.
In Format `1` wurde er signiert und die Signatur als Eintrag der Datei im Feld `fileSignatures` gespeichert.

## Hash-Wert der Signaturendatei

Für den Hash-Wert der Signaturendatei wird folgendes Verfahren angewendet:

- Es wird ein Zähler mit dem Wert `0` initialisiert.
- Vor jedem Wert wird der Zähler um 1 erhöht und sein Wert in variabler Länge übergeben.
- Dann folgt der Wert selbst.
- Dann folgt die Länge des Wertes in variabler Länge.

Damit hängt der Hash-Wert von der Position eines Wertes ab.

Texte werden in ihrer UTF-8-Kodierung eingespeist.
Werte, die in der Signaturendatei mit Base32 kodiert sind, also der öffentliche Schlüssel und die Einträge der Dateien, werden ebenfalls als Text eingespeist.
Es werden also die Bytes ihrer Base32-Zeichen benutzt und **nicht** die Binärwerte, die sie repräsentieren.
Da das Base32-Alphabet nur ASCII-Zeichen enthält, ist jedes Zeichen ein Byte.

Die Werte werden in der folgenden Reihenfolge eingespeist:

1. Erste Hälfte des Kontext-Schlüssels
2. Die Format-Kennung als Binärwert, also `01` für das Format mit der Kennung `1` und `02` für das Format mit der Kennung `2`.
3. Die Kontext-Id
4. Der Base32-Text des öffentlichen Schlüssels
5. Der Text des Zeitstempels
6. Der Text des Rechnernamens
7. Der Signaturtyp als Binärwert, also `01` für `Ed25519`, `02` für ECDSAP521 und `03` für ML-DSA
8. Die Dateinamen werden alphabetisch sortiert und dann jeweils folgendermaßen eingespeist:
    1. Der Name der Datei in UTF-8-Kodierung
    2. Der Base32-Text des Eintrags der Datei, also der Hash-Wert der Datei in Format `2` und die Signatur der Datei in Format `1`
9. Die zweite Hälfte des Kontext-Schlüssels

Danach wird der Hash-Wert aus diesen Werten entnommen.

### Beispiel

Zur Illustration wird hier das etwas abgewandelte Beispiel aus der Dokumentation genommen und gezeigt, welche Bytes in den Hash-Algorithmus gespeist werden.
Das Beispiel benutzt Format `1`.
In Format `2` ist die Format-Kennung `02` und die Einträge der Dateien sind die Base32-Texte der 64 Byte langen Hash-Werte der Dateien statt der Base32-Texte ihrer Signaturen:

Dies ist der Inhalt der Beispiel-Datei:

```
{
   "format": 1,
   "contextId": "Überführung",
   "publicKey": "HxVJVrrjQcgfvhPxJ45chrQrRCFWmgJ5JH8JGMv6xxj23xjH8P52",
   "timestamp": "2024-02-25 13:37:22 +05:30",
   "hostname": "BuildHost",
   "signatureType": 1,
   "fileSignatures": {
      "common.go": "mpmQrxWxqgwPmw54gm6hPMMv8pW4MFRjmJrfqH99H4q39vQgxVJ3vcj2qpcWPqVr337VRPJJ4X3CP8WR39VwgJQjJfW23RPWmhPQW2R",
      "filesigner": "WWQmj6822QrqcwP2j75pw2xf3Hvjpv97H2cXQqVx97WmGP77c25H28PQcjCCQv9MP8xp2cq46R9prQpqGVrGRCVV7gQJw6Q3r3cpp3R",
      "filesigner.exe": "3W9rJ3WGx6mVFFXjXQmMvJ4jw9XhQ7j3VGmhcRj2pF42JgGvP2frhQXg6V5QQvwPqxmcx7Wg86C7v3v4H9qWqPwCMcvpgxxJv3M7442",
      "maphelper/map_helper.go": "HXqJRpVH69Xpxgp9f9FpWMXQxF5rJPPGwFC2Hcp9hG979f4FR8Fgv6fG4mPqQxpW9x6R9RRvWXgGF5rpHW83gCGQr2hPfHMJ6G34J52",
      "set/set.go": "fvw537rpJq3QHHgqxFW8J85VCvjcgFrwRh8gH5wPh266f65V8XmjqGJG9pJ98xm9vMGfFp2jpr6qw4cv46G9vPX5J8F4cR9vG3M8R3R",
   },
   "dataSignature": "PCvCgQ9PFjf6hPCh4RvPHvCp47VghrmX96fwC2r43VhxJCXHXR4v2QX8wrwFjQRm4FqG56cM9wf4pf4hhMrR2JpM88Pf8pFxvmRhj2j"
}
```

Für das Beispiel soll der Wert der Kontext-Id `Überführung` sein.
Die Kontext-Bytes lauten dann `c3 9c 62 65 72 66 c3 bc 68 72 75 6e 67` und haben die Länge 13 (`0d`).

Folgende Werte werden dann an den Hash-Algorithmus übergeben:

| Bytes                                                                                                                                                                                                                                                                                                                  | Bedeutung                            |
|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|--------------------------------------|
| `8c 25 5a 6c 5a 75 d2 ab bc 34 c7 2f 38 a8 da db 7b 39 97 47 b1 9e 3e e8 d3 9a f9 cf 83 9a 39 03 c3 9c 62 65 72 66 c3`                                                                                                                                                                                                 | 1. Hälfte des Kontext-Schlüssels     |
| `01`                                                                                                                                                                                                                                                                                                                   | Zähler                               |
| `01`                                                                                                                                                                                                                                                                                                                   | Format-Kennung                       |
| `01`                                                                                                                                                                                                                                                                                                                   | Länge der Format-Kennung             |
| `02`                                                                                                                                                                                                                                                                                                                   | Zähler                               |
| `c3 9c 62 65 72 66 c3 bc 68 72 75 6e 67`                                                                                                                                                                                                                                                                               | Kontext-Id                           |
| `0d`                                                                                                                                                                                                                                                                                                                   | Länge der Kontext-Id                 |
| `03`                                                                                                                                                                                                                                                                                                                   | Zähler                               |
| `48 78 56 4a 56 72 72 6a 51 63 67 66 76 68 50 78 4a 34 35 63 68 72 51 72 52 43 46 57 6d 67 4a 35 4a 48 38 4a 47 4d 76 36 78 78 6a 32 33 78 6a 48 38 50 35 32`                                                                                                                                                          | Öffentlicher Schlüssel (Base32-Text) |
| `34`                                                                                                                                                                                                                                                                                                                   | Länge des öffentlichen Schlüssels    |
| `04`                                                                                                                                                                                                                                                                                                                   | Zähler                               |
| `32 30 32 34 2d 30 32 2d 32 35 20 31 33 3a 33 37 3a 32 32 20 2b 30 35 3a 33 30`                                                                                                                                                                                                                                        | Text des Zeitstempels                |
| `1a`                                                                                                                                                                                                                                                                                                                   | Länge des Zeitstempels               |
| `05`                                                                                                                                                                                                                                                                                                                   | Zähler                               |
| `42 75 69 6c 64 48 6f 73 74`                                                                                                                                                                                                                                                                                           | Host-Name                            |
| `09`                                                                                                                                                                                                                                                                                                                   | Länge des Host-Namens                |
| `06`                                                                                                                                                                                                                                                                                                                   | Zähler                               |
| `01`                                                                                                                                                                                                                                                                                                                   | Signaturtyp                          |
| `01`                                                                                                                                                                                                                                                                                                                   | Länge des Signaturtyps               |
| `07`                                                                                                                                                                                                                                                                                                                   | Zähler                               |
| `63 6f 6d 6d 6f 6e 2e 67 6f`                                                                                                                                                                                                                                                                                           | 1. Dateiname                         |
| `09`                                                                                                                                                                                                                                                                                                                   | Länge des 1. Dateinamens             |
| `08`                                                                                                                                                                                                                                                                                                                   | Zähler                               |
| `6d 70 6d 51 72 78 57 78 71 67 77 50 6d 77 35 34 67 6d 36 68 50 4d 4d 76 38 70 57 34 4d 46 52 6a 6d 4a 72 66 71 48 39 39 48 34 71 33 39 76 51 67 78 56 4a 33 76 63 6a 32 71 70 63 57 50 71 56 72 33 33 37 56 52 50 4a 4a 34 58 33 43 50 38 57 52 33 39 56 77 67 4a 51 6a 4a 66 57 32 33 52 50 57 6d 68 50 51 57 32 52` | Signatur der 1. Datei (Base32-Text)  |
| `67`                                                                                                                                                                                                                                                                                                                   | Länge der Signatur der 1. Datei      |
| `09`                                                                                                                                                                                                                                                                                                                   | Zähler                               |
| `66 69 6c 65 73 69 67 6e 65 72`                                                                                                                                                                                                                                                                                        | 2. Dateiname                         |
| `0a`                                                                                                                                                                                                                                                                                                                   | Länge des 2. Dateinamens             |
| `0a`                                                                                                                                                                                                                                                                                                                   | Zähler                               |
| `57 57 51 6d 6a 36 38 32 32 51 72 71 63 77 50 32 6a 37 35 70 77 32 78 66 33 48 76 6a 70 76 39 37 48 32 63 58 51 71 56 78 39 37 57 6d 47 50 37 37 63 32 35 48 32 38 50 51 63 6a 43 43 51 76 39 4d 50 38 78 70 32 63 71 34 36 52 39 70 72 51 70 71 47 56 72 47 52 43 56 56 37 67 51 4a 77 36 51 33 72 33 63 70 70 33 52` | Signatur der 2. Datei (Base32-Text)  |
| `67`                                                                                                                                                                                                                                                                                                                   | Länge der Signatur der 2. Datei      |
| `0b`                                                                                                                                                                                                                                                                                                                   | Zähler                               |
| `66 69 6c 65 73 69 67 6e 65 72 2e 65 78 65`                                                                                                                                                                                                                                                                            | 3. Dateiname                         |
| `0e`                                                                                                                                                                                                                                                                                                                   | Länge des 3. Dateinamens             |
| `0c`                                                                                                                                                                                                                                                                                                                   | Zähler                               |
| `33 57 39 72 4a 33 57 47 78 36 6d 56 46 46 58 6a 58 51 6d 4d 76 4a 34 6a 77 39 58 68 51 37 6a 33 56 47 6d 68 63 52 6a 32 70 46 34 32 4a 67 47 76 50 32 66 72 68 51 58 67 36 56 35 51 51 76 77 50 71 78 6d 63 78 37 57 67 38 36 43 37 76 33 76 34 48 39 71 57 71 50 77 43 4d 63 76 70 67 78 78 4a 76 33 4d 37 34 34 32` | Signatur der 3. Datei (Base32-Text)  |
| `67`                                                                                                                                                                                                                                                                                                                   | Länge der Signatur der 3. Datei      |
| `0d`                                                                                                                                                                                                                                                                                                                   | Zähler                               |
| `6d 61 70 68 65 6c 70 65 72 2f 6d 61 70 5f 68 65 6c 70 65 72 6e 65 72`                                                                                                                                                                                                                                                 | 4. Dateiname                         |
| `17`                                                                                                                                                                                                                                                                                                                   | Länge des 4. Dateinamens             |
| `0e`                                                                                                                                                                                                                                                                                                                   | Zähler                               |
| `48 58 71 4a 52 70 56 48 36 39 58 70 78 67 70 39 66 39 46 70 57 4d 58 51 78 46 35 72 4a 50 50 47 77 46 43 32 48 63 70 39 68 47 39 37 39 66 34 46 52 38 46 67 76 36 66 47 34 6d 50 71 51 78 70 57 39 78 36 52 39 52 52 76 57 58 67 47 46 35 72 70 48 57 38 33 67 43 47 51 72 32 68 50 66 48 4d 4a 36 47 33 34 4a 35 32` | Signatur der 4. Datei (Base32-Text)  |
| `67`                                                                                                                                                                                                                                                                                                                   | Länge der Signatur der 4. Datei      |
| `0f`                                                                                                                                                                                                                                                                                                                   | Zähler                               |
| `73 65 74 2f 73 65 74 6e 65 72`                                                                                                                                                                                                                                                                                        | 5. Dateiname                         |
| `0a`                                                                                                                                                                                                                                                                                                                   | Länge des 5. Dateinamens             |
| `10`                                                                                                                                                                                                                                                                                                                   | Zähler                               |
| `66 76 77 35 33 37 72 70 4a 71 33 51 48 48 67 71 78 46 57 38 4a 38 35 56 43 76 6a 63 67 46 72 77 52 68 38 67 48 35 77 50 68 32 36 36 66 36 35 56 38 58 6d 6a 71 47 4a 47 39 70 4a 39 38 78 6d 39 76 4d 47 66 46 70 32 6a 70 72 36 71 77 34 63 76 34 36 47 39 76 50 58 35 4a 38 46 34 63 52 39 76 47 33 4d 38 52 33 52` | Signatur der 5. Datei (Base32-Text)  |
| `67`                                                                                                                                                                                                                                                                                                                   | Länge der Signatur der 5. Datei      |
| `bc 68 72 75 6e 67 0d ad 02 d1 0f 9a 8d ae 22 6d 23 14 07 5e bc 81 c7 d3 eb 4c 71 a8 92 e7 c9 a5 6a 86 82 e4 fe f9 e7`                                                                                                                                                                                                 | 2. Hälfte des Kontext-Schlüssels     |

Danach wird daraus der SHA-3-512-Hash-Wert erzeugt, der für die Signatur der Signaturen-Datei benutzt wird.

## Signaturerzeugung

Die Hash-Werte werden für die Erzeugung der Signatur benötigt.

In Format `2` wird nur eine Signatur erzeugt: die Signatur des Hash-Wertes der Signaturendatei (`dataSignature`).
Die Hash-Werte der Dateien werden nicht einzeln signiert, da sie Teil der signierten Daten sind.
In Format `1` wurde zusätzlich der Hash-Wert jeder Datei signiert.
Die unten beschriebenen Verfahren gelten für jeden signierten Hash-Wert.

Beim Verfahren ECDSAP521 werden sie direkt so verwendet, wie sie von im Abschnitt [Hash-Werte der Dateien](#hash-werte-der-dateien) beschrieben wurden.

Beim Verfahren ML-DSA werden sie ebenfalls direkt als zu signierende Nachricht verwendet.
ML-DSA-65 wird in der "reinen" Variante (nicht in der Pre-Hash-Variante HashML-DSA) mit dem Kontext-String `filesigner` (UTF-8, `66 69 6c 65 73 69 67 6e 65 72`) und mit randomisierter ("hedged") Signierung benutzt.
Der öffentliche Schlüssel wird in der Roh-Kodierung nach FIPS 204 mit einer Länge von 1952 Bytes gespeichert.

Beim Verfahren Ed25519 ist das jedoch deutlich komplexer.
Ed25519 benötigt die vollständigen zu signierenden Daten und nicht nur deren Hash-Werte, da es selbst zwei Hash-Werte berechnet und dafür zweimal über die ganzen Daten gehen muss.
Das ist jedoch hier nicht möglich, da die Dateien beliebig groß sein können und Ed25519 kein Stream-Interface unterstützt.

Im [RFC8032](https://www.rfc-editor.org/rfc/rfc8032) wird eine Variante `Ed25519ph` beschrieben, wobei `ph` für pre-hashed steht.
Dieses Verfahren erwartet nur einen Hash-Wert.
Ein Text mit 32 Bytes Länge wird dem Hash-Wert vorangestellt und die Signatur dieser Daten berechnet. 
`Ed25519ph` wird hier **nicht** benutzt.

Stattdessen wird folgendes Verfahren verwendet:

- Es wird `Ed25519` benutzt.
- Der Hash-Wert wird links und rechts mit zwei Konstanten ergänzt.
- Es wird dann die Signatur dieses erweiterten Hash-Wertes berechnet.

Die beiden Konstanten haben die folgenden Werte:

| Ort    | Konstante                                           |
|:-------|:----------------------------------------------------|
| Links  | `44 97 72 da b6 a9 2b 43 c5 06 c4 92 06 37 58 e4`   |
| Rechts | `b8 16 17 05 8d 38 c4 50 2b 01 2f f9 49 9e 2d dc`   |

Dieses Verfahren ähnelt `Ed25519ph`, nur dass die 32 zusätzlichen Bytes auf je 16 Bytes links und rechts des Hash-Wertes aufgeteilt und andere Konstanten benutzt werden.

Beispiel:

Der Hash-Wert `ea f8 3a 32 32 e6 d0 68 ed 42 cb cf c4 7b b5 4b 28 3e c3 b6 66 54 cc c0 4e 4b 07 14 dd 02 f2 b9 58 e5 9b 05 20 aa c3 bb b5 7f d3 10 ac f9 e9 ab 5a ff 56 fa 20 5e 44 26 a0 1c 0c 3d 2a 4a ef 77` soll signiert werden.

Dann wird mit diesem Verfahren die Signatur der folgenden Daten berechnet:

`44 97 72 da b6 a9 2b 43 c5 06 c4 92 06 37 58 e4 ea f8 3a 32 32 e6 d0 68 ed 42 cb cf c4 7b b5 4b 28 3e c3 b6 66 54 cc c0 4e 4b 07 14 dd 02 f2 b9 58 e5 9b 05 20 aa c3 bb b5 7f d3 10 ac f9 e9 ab 5a ff 56 fa 20 5e 44 26 a0 1c 0c 3d 2a 4a ef 77 b8 16 17 05 8d 38 c4 50 2b 01 2f f9 49 9e 2d dc`

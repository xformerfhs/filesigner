# Technical specification

## General

This file describes the technical details of the calculation and verification of signatures.
The first part explains the cryptographic basics.
The second part specifies the individual calculation steps.

## Cryptographic basics

This system works with digital signatures.
The following parts are required to create a digital signature:

1. A cryptographically secure [hash method](https://en.wikipedia.org/wiki/Cryptographic_hash_function).
2. An [asymmetric encryption method](https://en.wikipedia.org/wiki/Public-key_cryptography) such as [RSA](https://en.wikipedia.org/wiki/RSA_(cryptosystem)) or [elliptic curves](https://en.wikipedia.org/wiki/Elliptic-curve_cryptography).

### Signature

To create a signature a cryptographically secure hash method is used to calculate a cryptographically secure [checksum](https://en.wikipedia.org/wiki/Checksum) from the data to be signed.
This cryptographically secure hash is then encrypted with the **private** - i.e. secret - key of an asymmetric encryption method.
This encrypted hash value is the digital signature.

An asymmetric encryption method uses a key pair consisting of a private and a public key.
The following rules apply with regard to encryption and decryption:

- What is __encrypted__ with the **public** key can only be __decrypted__ with the **private** key.
- What is __encrypted__ with the **private** key can only be __decrypted__ with the **public** key.

I.e. a message encrypted with **one** key can only decrypted with the **other** key of the key pair.

As the name suggests, the public key is known and is not kept secret.
The private key must be kept secret.

### Verification

For verification the verifier calculates the hash value of the received data using the same hash procedure as the creator of the data.
Then the signature is decrypted with the **public** - i.e. known - key of the creator.
The decrypted hash value from the signature is compared to the hash value that has been calculated locally.
If the two hash values match, the digital signature is valid, otherwise it is not.

### Meaning

If the verification is successful, it is ensured that the creator of the signature has used the private key that matches the public key.

The security of this procedure rests on two pillars:

1. The hash procedure ensures that an attacker cannot change the data in such a way that the same hash value is created with the changed data.
2. The encryption method ensures that the value of the private key cannot be deduced from knowledge of the public key.

### Selected methods

The SHA-3-512 method is used to calculate the hash value, i.e. [SHA-3](https://en.wikipedia.org/wiki/SHA-3) with a hash length of 512 bits (64 bytes).
This method was standardized by [NIST](https://www.nist.gov/) and is currently the most secure hash method with a very long and therefore still secure hash value length in the long term.

The signature methods used are [ML-DSA-65](https://csrc.nist.gov/pubs/fips/204/final), [Ed25519](https://en.wikipedia.org/wiki/EdDSA#Ed25519) and [ECDSA](https://en.wikipedia.org/wiki/Elliptic_Curve_Digital_Signature_Algorithm) with the curve [P-521](https://nvlpubs.nist.gov/nistpubs/SpecialPublications/NIST.SP.800-186.pdf).
ML-DSA-65 is the default.

ML-DSA (Module-Lattice-Based Digital Signature Algorithm) is the signature method standardized by NIST in [FIPS 204](https://csrc.nist.gov/pubs/fips/204/final), based on [CRYSTALS-Dilithium](https://pq-crystals.org/dilithium/).
It is considered secure against attacks by both classical and quantum computers.
The parameter set ML-DSA-65 is used, which has security category 3 and offers a good balance between security and size.

Ed25519 and ECDSA-P521 use elliptic curves as an asymmetric encryption method.
Elliptic curves with a key length of 256 are, as things stand, not as secure as previously thought and should no longer be used. Ed25519 should therefore no longer be used. ECDSA with the P521 curve is still considered secure.
Theoretically, elliptic curve schemes are vulnerable to attacks by quantum computers.
At present, there are no quantum computers with the necessary processing power, and it is unclear when — or even if — they will exist.

## Calculations

The following section describes how the individual calculations are performed.

Whenever the content of bytes is specified, these are given in hexadecimal notation.

Two values are used several times so that they are described here in advance:

### Counter of variable length

Counters or lengths are used for the calculation.
Their values are always used with as many bytes as necessary and no more.
The bytes are specified in the so-called [big-endian](https://de.wikipedia.org/wiki/Byte-Reihenfolge#Big-Endian-Format) format.

To illustrate this, here are a few examples of values with their encoding in variable length:

|    value | encoding (hexadecimal) |
|---------:|------------------------|
|      `0` | `00`                   |
|      `1` | `01`                   |
|    `255` | `ff`                   |
|    `300` | `01 2c`                |
|  `65432` | `ff 98`                |
| `100000` | `01 86 a0`             |

### Context key

The signatures need a "context id".
This context id is put into the hash calculation of every file.
However, the context id is user-supplied data.
An attacker could specify a malicious context id that could enable attacks[^1] on the signature algorithms.
In order to make such attacks impossible a context key is derived from the context id.
This context key is used in the hash calculations, not the context id.

[^1]: Currently no such attacks are known.

The context key is calculated from the context is as follows:

1. The characters of the context id are encoded in [`UTF-8`](https://en.wikipedia.org/wiki/UTF-8).
2. The length is appended in variable length encoding. This is referred to as the "extended context id".
3. Then the byte sequence of the extended context id is reversed and the SHA-3-256 value of this reversed extended context id is calculated.
4. From this hash with a length of 32 bytes a 64 byte key with the following parts is created:
    - Constant byte sequence `6f 00 11 21 3d 31 c2 3b c3 69 ab 0b 6d 8e 42 35`.
    - Hash value just calculated.
    - Constant byte sequence `30 2d 15 d7 37 d5 b1 df 45 ee 30 bc e0 0b 89 cc`.
5. This 64 byte key is used as the key for an [HMAC](https://en.wikipedia.org/wiki/HMAC) using [SHA-3](https://en.wikipedia.org/wiki/SHA-3)-512.
6. The SHA-3-512-HMAC value of the context id bytes is calculated with this key.
7. This generates a 64 byte HMAC value which is used as a padding to create the context key as follows:
    - The first 32 bytes of the HMAC value.
    - The extended context id.
    - The last 32 bytes of the HMAC value.

This context key is used in the calculation of all hash values.
    - First, the first half of the key is fed into the hash value.
    - Then all the data is fed into the hash value.
    - Finally, the second half of the key is fed into the hash value.
    - If the key length is odd, the first half of the key is one byte shorter than the second half.

An example shows this calculation rule using concrete values:

- The context id is `Überführung`.
- Step 1: The context bytes in UTF-8 encoding are `c3 9c 62 65 72 66 c3 bc 68 72 75 6e 67` and have the length 13 (`0d`).
- Step 2: The extended context ID has the value `c3 9c 62 65 72 66 c3 bc 68 72 75 6e 67 0d`.
- Step 3: The SHA-3-256 value of the reversed extended context id (`0d 67 6e 75 72 68 bc c3 66 72 65 62 9c c3`) is calculated which yields `86 3a fd 35 1e 70 d5 07 76 93 b5 73 6f 9b 7f 7e 8b ec a2 13 b1 56 a6 f5 91 6e 35 83 84 9a 17 ff`.
- Step 4: From this the following HMAC key is constructed: `6f 00 11 21 3d 31 c2 3b c3 69 ab 0b 6d 8e 42 35 | 86 3a fd 35 1e 70 d5 07 76 93 b5 73 6f 9b 7f 7e 8b ec a2 13 b1 56 a6 f5 91 6e 35 83 84 9a 17 ff | 30 2d 15 d7 37 d5 b1 df 45 ee 30 bc e0 0b 89 cc` (the `|` characters illustrate the boundaries of the individual parts and do not belong to the byte values).
- Steps 5 and 6: This is the key used to calculate the SHA-3-512 HMAC value of the context id (`c3 9c 62 65 72 66 c3 bc 68 72 75 6e 67`) which yields `8c 25 5a 6c 5a 75 d2 ab bc 34 c7 2f 38 a8 da db 7b 39 97 47 b1 9e 3e e8 d3 9a f9 cf 83 9a 39 03 ad 02 d1 0f 9a 8d ae 22 6d 23 14 07 5e bc 81 c7 d3 eb 4c 71 a8 92 e7 c9 a5 6a 86 82 e4 fe f9 e7`.
- Step 7: The context key is now formed from the first 32 bytes of the HMAC value, the extended context ID and the last 32 bytes of the HMAC value: `8c 25 5a 6c 5a 75 d2 ab bc 34 c7 2f 38 a8 da db 7b 39 97 47 b1 9e 3e e8 d3 9a f9 cf 83 9a 39 03 | c3 9c 62 65 72 66 c3 bc 68 72 75 6e 67 0d | ad 02 d1 0f 9a 8d ae 22 6d 23 14 07 5e bc 81 c7 d3 eb 4c 71 a8 92 e7 c9 a5 6a 86 82 e4 fe f9 e7` (the `|` characters illustrate the boundaries of the individual parts and do not belong to the byte values).

The context id `Überführung` is thus transformed into the context key `8c 25 5a 6c 5a 75 d2 ab bc 34 c7 2f 38 a8 da db 7b 39 97 47 b1 9e 3e e8 d3 9a f9 cf 83 9a 39 03 c3 9c 62 65 72 66 c3 bc 68 72 75 6e 67 0d ad 02 d1 0f 9a 8d ae 22 6d 23 14 07 5e bc 81 c7 d3 eb 4c 71 a8 92 e7 c9 a5 6a 86 82 e4 fe f9 e7`.

For the following hash calculations the byte sequence `8c 25 5a 6c 5a 75 d2 ab bc 34 c7 2f 38 a8 da db 7b 39 97 47 b1 9e 3e e8 d3 9a f9 cf 83 9a 39 03 c3 9c 62 65 72 66 c3` is always fed in at the beginning and the byte sequence `bc 68 72 75 6e 67 0d ad 02 d1 0f 9a 8d ae 22 6d 23 14 07 5e bc 81 c7 d3 eb 4c 71 a8 92 e7 c9 a5 6a 86 82 e4 fe f9 e7` is fed in at the end.

## Hash values of the files

The hash values of the files are calculated by passing the following values to the hash algorithm [SHA-3-512](https://de.wikipedia.org/wiki/SHA-3) in the following order:

1. First half of the context key
2. Bytes of the file content
3. Length of the file with variable length
4. Second half of the context key

The hash value is then read out.
In format `2` it is stored as the file's entry in the field `fileHashes`.
In format `1` it was signed and the signature was stored as the file's entry in the field `fileSignatures`.

## Hash value of the signature file

The following procedure is used for the hash value of the signature file:

- A counter is initialized with the value `0`.
- Before each value, the counter is incremented by 1 and its value is passed in variable length.
- This is followed by the value itself.
- This is followed by the length of the value in variable length.

The hash value therefore depends on the position of a value.

Text values are fed in with their UTF-8 encoding.
Values that are encoded with Base32 in the signature file, i.e. the public key and the file entries, are also fed in as text.
So the bytes of their Base32 characters are used and **not** the binary values they represent.
As the Base32 alphabet only contains ASCII characters, each character is one byte.

The values are fed in in the following order:

1. First half of the context key
2. Format identifier as a binary value, i.e. `01` for the format with the identifier `1` and `02` for the format with the identifier `2`
3. Context ID
4. Base32 text of the public key
5. timestamp text
6. Computer name
7. Signature type as a binary value, i.e. `01` for `Ed25519`, `02` for ECDSAP521 and `03` for ML-DSA
8. The file names are sorted alphabetically and then fed in as follows:
    1. UTF-8 encoded name of the file
    2. Base32 text of the file entry, i.e. the file hash in format `2` and the file signature in format `1`
9. Second half of the context key

The hash value is then taken from these values.

### Example

To illustrate this, the slightly modified example from the documentation is used here to show which bytes are fed into the hash algorithm.
The example uses format `1`.
In format `2` the format identifier is `02` and the file entries are the Base32 texts of the 64 byte hash values of the files instead of the Base32 texts of their signatures:

This is the content of the example file:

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

For the example, the value of the context ID should be `Überführung`.
This is German and means `transfer`.
This word is used here to demonstrate the encoding of non-ASCII characters in UTF-8.

The context bytes are then `c3 9c 62 65 72 66 c3 bc 68 72 75 6e 67` and have the length 13 (`0d`).

The following values are then passed to the hash algorithm:

| Bytes                                                                                                                                                                                                                                                                                                                  | Meaning                            |
|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|------------------------------------|
| `8c 25 5a 6c 5a 75 d2 ab bc 34 c7 2f 38 a8 da db 7b 39 97 47 b1 9e 3e e8 d3 9a f9 cf 83 9a 39 03 c3 9c 62 65 72 66 c3`                                                                                                                                                                                                 | 1. half of the context key         |
| `01`                                                                                                                                                                                                                                                                                                                   | Counter                            |
| `01`                                                                                                                                                                                                                                                                                                                   | Format ID                          |
| `01`                                                                                                                                                                                                                                                                                                                   | Length of format ID                |
| `02`                                                                                                                                                                                                                                                                                                                   | Counter                            |
| `c3 9c 62 65 72 66 c3 bc 68 72 75 6e 67`                                                                                                                                                                                                                                                                               | Context ID                         |
| `0d`                                                                                                                                                                                                                                                                                                                   | Length of context ID               |
| `03`                                                                                                                                                                                                                                                                                                                   | Counter                            |
| `48 78 56 4a 56 72 72 6a 51 63 67 66 76 68 50 78 4a 34 35 63 68 72 51 72 52 43 46 57 6d 67 4a 35 4a 48 38 4a 47 4d 76 36 78 78 6a 32 33 78 6a 48 38 50 35 32`                                                                                                                                                          | Public key (Base32 text)           |
| `34`                                                                                                                                                                                                                                                                                                                   | Length of public key               |
| `04`                                                                                                                                                                                                                                                                                                                   | Counter                            |
| `32 30 32 34 2d 30 32 2d 32 35 20 31 33 3a 33 37 3a 32 32 20 2b 30 35 3a 33 30`                                                                                                                                                                                                                                        | Timestamp                          |
| `1a`                                                                                                                                                                                                                                                                                                                   | Length of timestamp                |
| `05`                                                                                                                                                                                                                                                                                                                   | Counter                            |
| `42 75 69 6c 64 48 6f 73 74`                                                                                                                                                                                                                                                                                           | Hostname                           |
| `09`                                                                                                                                                                                                                                                                                                                   | Length of Hostname                 |
| `06`                                                                                                                                                                                                                                                                                                                   | Counter                            |
| `01`                                                                                                                                                                                                                                                                                                                   | Signature type                     |
| `01`                                                                                                                                                                                                                                                                                                                   | Length of signature type           |
| `07`                                                                                                                                                                                                                                                                                                                   | Counter                            |
| `63 6f 6d 6d 6f 6e 2e 67 6f`                                                                                                                                                                                                                                                                                           | 1. file name                       |
| `09`                                                                                                                                                                                                                                                                                                                   | Length of 1. file name             |
| `08`                                                                                                                                                                                                                                                                                                                   | Counter                            |
| `6d 70 6d 51 72 78 57 78 71 67 77 50 6d 77 35 34 67 6d 36 68 50 4d 4d 76 38 70 57 34 4d 46 52 6a 6d 4a 72 66 71 48 39 39 48 34 71 33 39 76 51 67 78 56 4a 33 76 63 6a 32 71 70 63 57 50 71 56 72 33 33 37 56 52 50 4a 4a 34 58 33 43 50 38 57 52 33 39 56 77 67 4a 51 6a 4a 66 57 32 33 52 50 57 6d 68 50 51 57 32 52` | Signature of 1. file (Base32 text) |
| `67`                                                                                                                                                                                                                                                                                                                   | Length of signature of 1. file     |
| `09`                                                                                                                                                                                                                                                                                                                   | Counter                            |
| `66 69 6c 65 73 69 67 6e 65 72`                                                                                                                                                                                                                                                                                        | 2. file name                       |
| `0a`                                                                                                                                                                                                                                                                                                                   | Length of 2. file name             |
| `0a`                                                                                                                                                                                                                                                                                                                   | Counter                            |
| `57 57 51 6d 6a 36 38 32 32 51 72 71 63 77 50 32 6a 37 35 70 77 32 78 66 33 48 76 6a 70 76 39 37 48 32 63 58 51 71 56 78 39 37 57 6d 47 50 37 37 63 32 35 48 32 38 50 51 63 6a 43 43 51 76 39 4d 50 38 78 70 32 63 71 34 36 52 39 70 72 51 70 71 47 56 72 47 52 43 56 56 37 67 51 4a 77 36 51 33 72 33 63 70 70 33 52` | Signature of 2. file (Base32 text) |
| `67`                                                                                                                                                                                                                                                                                                                   | Length of signature of 2. file     |
| `0b`                                                                                                                                                                                                                                                                                                                   | Counter                            |
| `66 69 6c 65 73 69 67 6e 65 72 2e 65 78 65`                                                                                                                                                                                                                                                                            | 3. file name                       |
| `0e`                                                                                                                                                                                                                                                                                                                   | Length of 3. file name             |
| `0c`                                                                                                                                                                                                                                                                                                                   | Counter                            |
| `33 57 39 72 4a 33 57 47 78 36 6d 56 46 46 58 6a 58 51 6d 4d 76 4a 34 6a 77 39 58 68 51 37 6a 33 56 47 6d 68 63 52 6a 32 70 46 34 32 4a 67 47 76 50 32 66 72 68 51 58 67 36 56 35 51 51 76 77 50 71 78 6d 63 78 37 57 67 38 36 43 37 76 33 76 34 48 39 71 57 71 50 77 43 4d 63 76 70 67 78 78 4a 76 33 4d 37 34 34 32` | Signature of 3. file (Base32 text) |
| `67`                                                                                                                                                                                                                                                                                                                   | Length of signature of 3. file     |
| `0d`                                                                                                                                                                                                                                                                                                                   | Counter                            |
| `6d 61 70 68 65 6c 70 65 72 2f 6d 61 70 5f 68 65 6c 70 65 72 6e 65 72`                                                                                                                                                                                                                                                 | 4. file name                       |
| `17`                                                                                                                                                                                                                                                                                                                   | Length of 4. file name             |
| `0e`                                                                                                                                                                                                                                                                                                                   | Counter                            |
| `48 58 71 4a 52 70 56 48 36 39 58 70 78 67 70 39 66 39 46 70 57 4d 58 51 78 46 35 72 4a 50 50 47 77 46 43 32 48 63 70 39 68 47 39 37 39 66 34 46 52 38 46 67 76 36 66 47 34 6d 50 71 51 78 70 57 39 78 36 52 39 52 52 76 57 58 67 47 46 35 72 70 48 57 38 33 67 43 47 51 72 32 68 50 66 48 4d 4a 36 47 33 34 4a 35 32` | Signature of 4. file (Base32 text) |
| `67`                                                                                                                                                                                                                                                                                                                   | Length of signature of 4. file     |
| `0f`                                                                                                                                                                                                                                                                                                                   | Counter                            |
| `73 65 74 2f 73 65 74 6e 65 72`                                                                                                                                                                                                                                                                                        | 5. file name                       |
| `0a`                                                                                                                                                                                                                                                                                                                   | Length of 5. file name             |
| `10`                                                                                                                                                                                                                                                                                                                   | Counter                            |
| `66 76 77 35 33 37 72 70 4a 71 33 51 48 48 67 71 78 46 57 38 4a 38 35 56 43 76 6a 63 67 46 72 77 52 68 38 67 48 35 77 50 68 32 36 36 66 36 35 56 38 58 6d 6a 71 47 4a 47 39 70 4a 39 38 78 6d 39 76 4d 47 66 46 70 32 6a 70 72 36 71 77 34 63 76 34 36 47 39 76 50 58 35 4a 38 46 34 63 52 39 76 47 33 4d 38 52 33 52` | Signature of 5. file (Base32 text) |
| `67`                                                                                                                                                                                                                                                                                                                   | Length of signature of 5. file     |
| `bc 68 72 75 6e 67 0d ad 02 d1 0f 9a 8d ae 22 6d 23 14 07 5e bc 81 c7 d3 eb 4c 71 a8 92 e7 c9 a5 6a 86 82 e4 fe f9 e7`                                                                                                                                                                                                 | 2. half of context key             |

The SHA-3-512 hash value is then generated, which is used to sign the signature file.

## Signature generation

The hash values are required to generate the signature.

In format `2` only one signature is generated: the signature of the hash value of the signature file (`dataSignature`).
The hash values of the files are not signed individually, as they are part of the signed data.
In format `1` the hash value of each file was signed as well.
The procedures described below apply to every signed hash value.

In the ECDSAP521 procedure, they are used directly as described in the [Hash values of files](#hash-values-of-the-files) section.

In the ML-DSA procedure, they are also used directly as the message to be signed.
ML-DSA-65 is used in its "pure" variant (not the pre-hash variant HashML-DSA) with the context string `filesigner` (UTF-8, `66 69 6c 65 73 69 67 6e 65 72`) and hedged (randomized) signing.
The public key is stored in the raw encoding of FIPS 204 with a length of 1952 bytes.

With the Ed25519 procedure, however, this is much more complex.
Ed25519 requires the complete data to be signed and not just its hash values, as it calculates two hash values itself and has to go over the entire data twice to do so.
However, this is not possible here, as the files can be of any size and Ed25519 does not support a stream interface.

[RFC8032](https://www.rfc-editor.org/rfc/rfc8032) describes a variant 'Ed25519ph', where 'ph' stands for pre-hashed.
This procedure only expects a hash value.
A text with a length of 32 bytes is placed in front of the hash value and the signature of this data is calculated.
`Ed25519ph` is **not** used here.

Instead, the following procedure is used:

- `Ed25519` is used.
- Two constants are added to the left and right of the hash value.
- The signature of this extended hash value is then calculated.

The two constants have the following values:

| location | constant                                          |
|:---------|:--------------------------------------------------|
| Left     | `44 97 72 da b6 a9 2b 43 c5 06 c4 92 06 37 58 e4` |
| Right    | `b8 16 17 05 8d 38 c4 50 2b 01 2f f9 49 9e 2d dc` |

This procedure is similar to `Ed25519ph`, except that the 32 additional bytes are divided into 16 bytes each to the left and right of the hash value and other constants are used.

Example:

The hash value `ea f8 3a 32 32 e6 d0 68 ed 42 cb cf c4 7b b5 4b 28 3e c3 b6 66 54 cc c0 4e 4b 07 14 dd 02 f2 b9 58 e5 9b 05 20 aa c3 bb b5 7f d3 10 ac f9 e9 ab 5a ff 56 fa 20 5e 44 26 a0 1c 0c 3d 2a 4a ef 77` is to be signed.

The signature of the following data is then calculated using this procedure:

`44 97 72 da b6 a9 2b 43 c5 06 c4 92 06 37 58 e4 ea f8 3a 32 32 e6 d0 68 ed 42 cb cf c4 7b b5 4b 28 3e c3 b6 66 54 cc c0 4e 4b 07 14 dd 02 f2 b9 58 e5 9b 05 20 aa c3 bb b5 7f d3 10 ac f9 e9 ab 5a ff 56 fa 20 5e 44 26 a0 1c 0c 3d 2a 4a ef 77 b8 16 17 05 8d 38 c4 50 2b 01 2f f9 49 9e 2d dc`

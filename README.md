# Choose an idea

1. Byg egen lille database

En persistent key-value database, der gemmer data direkte i binære filer uden PostgreSQL eller SQLite.
Lærer: datastrukturer, filsystemer, serialisering, indeksering og performance.

## Fremtidige udvidelser

> Implementér en TCP-server oven på databasen, så BatDB
> kan hostes på Server og tilgås via en selvstændig
> klient over netværket.

# BatDB – Personal Project
test

## Udvikling

Kør fra projektroden:

- `go fmt ./...` – formatér Go-koden, inklusive testfiler.
- `go test ./...` – kør tests i alle projektets pakker.

## Roadmap

| Fase | Funktionalitet             |
| ---- | -------------------------- |
| 1    | In-memory storage          |
| 2    | CLI og kommandoer          |
| 3    | Persistent binært filformat|
| 4    | In-memory indeks           |
| 5    | Log compaction             |
| 6    | Concurrency                |
| 7    | Crash recovery             |
| 8    | Tests og benchmarks        |
|      | **Samlet**                 |


# Fase 1 – In-memory storage

## Formål

Implementér en simpel key-value storage engine i Go,
hvor alle data opbevares i hukommelsen.

Storage engine skal fungere uafhængigt af CLI og
fremtidig netværkskommunikation.

## Opgaver

- [X] Initialisér et Go module
- [X] Opret projektets mappestruktur
- [X] Definér en DB struct
- [ ] Implementér en constructor
- [ ] Implementér SET
- [ ] Implementér GET
- [ ] Implementér DELETE
- [ ] Implementér EXISTS
- [ ] Implementér COUNT
- [ ] Skriv unit tests

## Funktionelle krav

| Kommando | Funktion                         |
| -------- | -------------------------------- |
| SET      | Gem eller overskriv en key-value |
| GET      | Hent værdien for en key          |
| DELETE   | Slet en eksisterende key         |
| EXISTS   | Kontrollér, om en key eksisterer |
| COUNT    | Returnér antallet af keys        |

## Tekniske krav

- Brug Go's standardbibliotek.
- Keys repræsenteres som string.
- Values repræsenteres som []byte.
- Storage engine skal være uafhængig af CLI.
- Alle data opbevares i hukommelsen.
- Ingen eksterne dependencies.

## Overvejelser

- Hvilken datastruktur skal anvendes?
- Hvorfor anvende pointer receivers?
- Hvorfor anvende []byte frem for string?
- Hvordan håndteres ikke-eksisterende keys?
- Hvordan håndteres overskrivning af values?
- Hvordan undgås utilsigtet ændring af gemte byte slices?

## Testscenarier

- [ ] Gem og hent en value
- [ ] Overskriv en eksisterende value
- [ ] Hent en ikke-eksisterende key
- [ ] Slet en eksisterende key
- [ ] Slet en ikke-eksisterende key
- [ ] Kontrollér, om en key eksisterer
- [ ] Kontrollér antallet af keys
- [ ] Gem og hent en tom value
- [ ] Kontrollér ejerskab af byte slices

## Definition of Done

- Alle funktionelle krav er implementeret.
- Alle unit tests består med go test ./...
- Storage engine fungerer uafhængigt af CLI.
- Implementeringen er forstået og dokumenteret.

## Afgrænsning

Følgende implementeres først i senere faser:

- CLI
- Persistence
- Indeksering af diskdata
- Concurrency
- Crash recovery
- TCP-server

## Estimeret arbejdstid

2 timer.

## Milepæl

En fungerende in-memory key-value storage engine,
der kan anvendes og testes direkte fra Go.


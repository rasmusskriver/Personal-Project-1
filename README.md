# Choose an idea

1. Byg egen lille database

En persistent key-value database, der gemmer data direkte i binære filer uden PostgreSQL eller SQLite.
Lærer: datastrukturer, filsystemer, serialisering, indeksering og performance.

# BatDB – Personal Project

## Roadmap

| Fase | Funktionalitet             | Estimeret arbejdstid |
| ---- | -------------------------- | -------------------- |
| 1    | CLI og kommandoer          | 3 timer              |
| 2    | In-memory storage          | 2 timer              |
| 3    | Persistent binært filformat| 6 timer              |
| 4    | In-memory indeks           | 5 timer              |
| 5    | Log compaction             | 6 timer              |
| 6    | Concurrency                | 6 timer              |
| 7    | Crash recovery             | 6 timer              |
| 8    | Tests og benchmarks        | 6 timer              |
|      | **Samlet**                 | **40 timer**         |

## Fremtidige udvidelser

> Implementér en TCP-server oven på databasen, så BatDB
> kan hostes på Server og tilgås via en selvstændig
> klient over netværket.

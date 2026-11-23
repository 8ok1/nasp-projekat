# Key-Value Storage Engine (NASP 2026/2027)

Konzolna aplikacija i sistem za skladištenje podataka zasnovan na **LSM-tree (Log-Structured Merge-tree)** arhitekturi, razvijen u programskom jeziku **Go** u okviru predmeta *Napredni algoritmi i strukture podataka* na Fakultetu tehničkih nauka u Novom Sadu (školska godina 2026/2027).

---

## Arhitektura i tokovi podataka

Sistem je dizajniran za visoku propusnu moć pri upisu (*write-optimized*) uz korišćenje hijerarhijskih memorijskih i disk struktura:

### Write Path
1. Svaki zahtev za upis (`PUT`) ili logičko brisanje (`DELETE`) se najpre zapisuje u append-only **Write-Ahead Log (WAL)** na disku radi obezbeđivanja trajnosti podataka.
2. Nakon potvrde iz WAL-a, podatak se upisuje u **Memtable** u radnoj memoriji.
3. Kada Memtable dostigne definisani kapacitet, zapisi se sortiraju po ključu i vrši se *flush* na disk u vidu novog **SSTable** fajla.
4. Nakon upisa nove tabele proveravaju se uslovi za kompakciju i po potrebi se pokreće odgovarajući algoritam kompakcije kroz nivoe LSM stabla.

### Read Path
Pri zahtevu za čitanje (`GET`), pretraga teče od najbržih memorijskih struktura ka disku:
1. **Memtable** (aktivni i *read-only* segmenti)
2. **LRU Cache**
3. **Bloom Filter** za brzu eliminaciju SSTable fajlova koji sigurno ne sadrže traženi ključ
4. **SSTable Summary** za sužavanje opsega pretrage
5. **SSTable Index** za pronalaženje tačnog *offset*-a na disku
6. **SSTable Data** za čitanje samog zapisa

---

## Ključne komponente i funkcionalnosti

### Osnovne strukture podataka
* **Write-Ahead Log (WAL):** Segmentirani log na disku fiksne dužine u blokovima, sa proverom integriteta podataka putem **CRC** polja, podrškom za fragmentaciju zapisa, *padding* blokova, *trailing canary* poljem i direktnom sinhronizacijom sa diskom (`fdatasync`).
* **Memtable:** Konfigurabilna memorijska struktura sa podrškom za više implementacija (**Hash Map**, **Skip List**, **B-Tree**) i rad sa $N$ instanci istovremeno ($N-1$ *read-only* i 1 *read-write*).
* **SSTable (Sorted String Table):** Sastoji se iz odvojenih segmenata:
  * `Data` – sortirani zapisi ključ-vrednost
  * `Filter` – Bloom Filter svih ključeva
  * `Index` – indeks sa ključevima i *offset*-ima u Data segmentu
  * `Summary` – proređeni indeks za Index strukturu sa minimalnim i maksimalnim ključem
  * `Metadata` – **Merkle stablo** za kriptografsku validaciju integriteta podataka
  * *Kompresija i optimizacija:* Podržava *variable-length encoding* za numerička polja, *delta encoding* nad ključevima i *data block hash index*.
* **LSM Stablo & Kompakcije:** Hijerarhijska organizacija SSTable fajlova po nivoima uz podršku za **Size-Tiered**, **Leveled** i **Hibridni** algoritam kompakcije, kao i **MANIFEST** logove za oporavak stanja stabla.
* **Block Manager & Block Cache:** Sav I/O pristup disku odvija se isključivo kroz sloj blokova fiksne veličine (4KB, 8KB ili 16KB) uz integrisani **LRU Block Cache**.
* **LRU Cache:** Memorijski keš za najčešće čitane zapise sa automatskom invalidacijom zastarelih verzija pri ažuriranju ili brisanju.

### Napredne operacije i proširenja
* **Probabilističke strukture podataka:** Ugrađena podrška (uz *merge* operatore tokom čitanja i kompakcija) za:
  * **Bloom Filter** (provera pripadnosti skupu)
  * **Count-Min Sketch** (procena učestalosti događaja)
  * **HyperLogLog** (procena kardinalnosti skupa)
  * **SimHash** (čuvanje *fingerprint*-a teksta i računanje Hemingove udaljenosti)
* **Pretraga i iteracija:** `PREFIX_SCAN` i `RANGE_SCAN` sa podrškom za paginaciju, kao i interaktivni iteratori (`PREFIX_ITERATE`, `RANGE_ITERATE`) sa `next` i `stop` kontrolama.
* **Transakcije i upravljanje podacima:**
  * Atomične `BATCH_WRITE` i `DELETE_RANGE` operacije.
  * **TTL (Time-To-Live)** podrška za automatsko isticanje i fizičko uklanjanje zapisa tokom kompakcija.
  * **BLOB skladištenje** za velike vrednosti koje prelaze zadati prag.
  * **Keyspaces** za logičku izolaciju podataka (zaseban Memtable i LSM stablo po *keyspace*-u).
* **Zaštita i oporavak podataka:**
  * **Token Bucket** rate limiter čije se stanje perzistira unutar samog sistema.
  * *In-memory* **Snapshot**-ovi, fizički **Checkpoint**-ovi putem *hard link*-ova, kao i puni i inkrementalni **Backup** sa mogućnošću restauracije.

---

## Pokretanje i konfiguracija

### Preduslovi
* **Go** (verzija 1.22 ili novija)

### Instalacija i pokretanje
```bash
# Kloniranje repozitorijuma
git clone <URL_REPOZITORIJUMA>
cd <NAZIV_FOLDERA>

# Pokretanje aplikacije
go run ./cmd/main.go
```

### Konfiguracija
Svi parametri sistema (veličina bloka, kapacitet i tip Memtable-a, broj Memtable instanci, algoritam kompakcije, prag za BLOB, stepen proređenosti Summary-ja, parametri Token Bucket-a itd.) učitavaju se iz eksternog konfiguracionog fajla (`config.yaml` / `config.json`) prilikom pokretanja. Za parametre koji nisu navedeni u fajlu koriste se podrazumevane (*default*) vrednosti.

---

## Primeri komandi

```text
PUT <keyspace> <key> <value> [ttl]
GET <keyspace> <key>
DELETE <keyspace> <key>
PREFIX_SCAN <keyspace> <prefix> <page_number> <page_size>
RANGE_SCAN <keyspace> <start_key> <end_key> <page_number> <page_size>
VALIDATE_MERKLE <sstable_id>
```

---

## Napomene o implementaciji
* Kompletna binarna serijalizacija svih zapisa i struktura na disku implementirana je ručno korišćenjem standardnog Go paketa `encoding/binary`, bez oslanjanja na eksterne biblioteke za serijalizaciju.

---

## Tim

* **Bogdan Marković** – [@8ok1](https://github.com/8ok1)
* **Anđela Petković** – [@a-petkoviiic](https://github.com/a-petkoviiic)
* **Miloš Savić** – [@MisaNjavic](https://github.com/MisaNjavic)
* **Lea Kinđer** – [@leakindjer](https://github.com/leakindjer)
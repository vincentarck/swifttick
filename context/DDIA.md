### 📘 Rangkuman Strategis: DDIA Bab 1 – Bab 3

#### **Bab 1: Reliability, Scalability, & Maintainability**

* **Point Penting:** Sistem harus tetap bekerja (Reliable) meskipun terjadi gangguan (*faults*). Skalabilitas bukan soal "bisa besar", tapi soal "parameter beban" (RPS, volume data) dan bagaimana performa (p95/p99 latency) merespon beban tersebut.
* **Filosofi EM:** Kita berhenti menjadi *coder* dan mulai menjadi *System Designer*. Tugas kita adalah mengelola *complexity* agar sistem tetap mudah dioperasikan (Maintainable).

#### **Bab 2: Data Models & Query Languages**

* **Point Penting:** Perdebatan SQL vs NoSQL bukan soal "mana yang lebih baik", tapi soal struktur data. Relational unggul dalam *joins* dan *consistency*, sementara Document (JSON) unggul dalam *locality* dan *schema flexibility* (*Schema-on-Read*).
* **Filosofi EM:** Memilih model data adalah keputusan bisnis. Gunakan **Hybrid Model** (Relational untuk transaksi, JSONB untuk fleksibilitas fitur).

#### **Bab 3: Storage & Retrieval**

* **Point Penting:** Memahami apa yang terjadi di balik layar disk. B-Trees (standar Postgres) sangat cepat untuk *read*, sementara LSM-Trees unggul untuk *write-heavy workloads*. Optimasi index adalah kunci efisiensi IOPS.
* **Filosofi EM:** Memahami penyimpanan = Memahami biaya (FinOps). Index yang tidak efisien = Pemborosan uang di Cloud.

---

### 🚀 SwiftTick: Scenario Mapping (Battle-Tested)

| Skenario | Deskripsi (Happy Path & Failure) | Implementasi Teknis (DDIA Alignment) |
| --- | --- | --- |
| **Best Case** (Happy Path) | User memesan tiket saat trafik normal. | Request diproses via **Optimistic Locking** (Bab 7/3), response < 200ms, data konsisten di DB. |
| **Edge Case** (Ticket War) | 50.000 user memperebutkan 100 tiket di detik ke-0. | Terjadi **High Contention**. Sistem melakukan *retry* otomatis. User yang gagal mendapat error 409 (Conflict) secara instan (*Fail-fast*). |
| **Failure Scenario** (Partial Failure) | Database melambat karena *connection pool* penuh. | **Circuit Breaker** aktif. Aplikasi berhenti mengirim request ke DB dan langsung mengembalikan 503 (Service Unavailable) untuk menjaga stabilitas. |
| **Crash Scenario** (Catastrophic) | Server DB mati total atau Disk Full. | Sistem masuk ke **Recovery Mode**. Idempotency key di tabel terpisah memastikan saat sistem naik kembali, tidak ada user yang di-*charge* dua kali. |

---

### 🛠️ Optimasi Maksimal (Silicon Valley Standard)

#### **1. Optimasi Kodingan (Application Layer)**

* **Structured Logging:** Jangan hanya `log("error")`. Gunakan format JSON yang menyertakan `idempotency_key` dan `request_id`. Ini krusial untuk **Human Operability** (Bab 1).
* **Context Control:** Gunakan `context.WithTimeout` (misal 500ms) untuk setiap query. Jangan biarkan query "zombie" memakan resource server selamanya.
* **Graceful Shutdown:** Pastikan aplikasi menyelesaikan transaksi yang sedang berjalan sebelum mati saat proses *auto-scaling*.

#### **2. Optimasi Database (Storage Layer)**

* **Denormalisasi JSONB:** Simpan `event_details` di tabel `tickets`. Ini menghilangkan *3-way JOIN* yang mahal saat *Ticket War*. Sesuai prinsip **Data Locality** (Bab 2).
* **Index Tuning:** Gunakan **GIN Index** untuk kolom JSONB, tapi hanya pada field yang sering dicari. Hapus index yang tidak terpakai untuk mengurangi **Write Amplification** (Bab 3).
* **Connection Pooling:** Gunakan *PgBouncer* di depan Postgres agar aplikasi bisa menangani ribuan koneksi tanpa menghabiskan memori DB.

#### **3. Optimasi Cloud & FinOps (Infrastructure Layer)**

* **Right-Sizing:** Gunakan metrik `DBPoolInUseConnections`. Jika penggunaan puncak hanya 20%, turunkan tier database Anda (hemat biaya ~40%).
* **Auto-scaling Policy:** Jangan scale berdasarkan CPU, tapi scale berdasarkan **Request Queue Latency**.
* **Storage Tiering:** Pindahkan data booking yang sudah lewat 1 tahun ke *Cold Storage* (S3 Glacier) untuk menghemat biaya EBS/SSD (FinOps Practice).

---

### 📊 Metrics to Measure (The EM Dashboard)

Seorang EM tidak melihat baris kode, tapi melihat grafik. Berikut adalah metrik yang harus ada di dashboard Anda:

1. **Reliability (SLI/SLO):**
* **Availability:** % Request sukses (Target: 99.9%).
* **p95 & p99 Latency:** Waktu respon untuk 95% dan 99% user. Jika p99 naik tajam, artinya ada "antrean" di sistem.


2. **Scalability (Load Parameters):**
* **RPS (Requests Per Second):** Mengetahui kapan "Ticket War" dimulai.
* **Lock Contention Rate:** Berapa banyak request yang gagal karena konflik versi (Optimistic Lock).


3. **FinOps (Business Value):**
* **Unit Cost:** Biaya infrastruktur per 1 tiket yang terjual.
* **Idempotency Hit Rate:** Berapa banyak uang yang diselamatkan dari potensi *double-refund*.




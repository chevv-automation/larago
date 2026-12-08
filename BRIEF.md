# Project Brief — Larago

## 1. Ringkasan Aplikasi
**Larago** adalah starter kit aplikasi web full-stack bergaya panel admin (*admin-style web app*) yang dibangun di atas **Laravel for Go** (`go.laravel.com v0.2.0`) dengan frontend **Inertia v3 + React 19 + TypeScript + Tailwind CSS v4** (dan Vite+ / `vp`).

Aplikasi ini bukan aplikasi bisnis akhir (seperti POS, LMS, atau CRM jadi), melainkan **fondasi siap pakai** yang menyediakan seluruh infrastruktur inti yang hampir selalu dibutuhkan aplikasi web modern—autentikasi, otorisasi berbasis peran (RBAC), audit trail, manajemen pengaturan, notifikasi, API token, hingga generator modul CRUD (`make:module`)—sehingga tim bisa langsung membangun fitur bisnis utama tanpa mengulang boilerplate.

---

## 2. Tujuan Utama
1. **Mempercepat waktu pengembangan** aplikasi admin/dashboard/SaaS internal berbasis Go dengan pola kerja seproduktif ekosistem Laravel.
2. **Menstandarkan keamanan & tata kelola akses** sejak hari pertama (RBAC granular `module.action`, session tracking, 2FA TOTP, rate limiting, dan audit log transaksional).
3. **Menjaga konsistensi arsitektur** melalui deklarasi modul terpusat (`modules/modules.go`), generic repository (`repositories.CRUD[T, K]`), serta scaffold otomatis (`go run . make:module`).
4. **Menyediakan API & UI terintegrasi** dalam satu codebase monolith modern (Inertia SSR-ready untuk web + Bearer token JSON API untuk integrasi eksternal).

---

## 3. Arsitektur & Stack Teknologi

| Lapisan | Teknologi / Implementasi | Lokasi Utama |
| --- | --- | --- |
| **Backend Core** | Go 1.27+, Laravel for Go (`go.laravel.com`) | `main.go`, `bootstrap/app.go` |
| **Database** | PostgreSQL (`pgx/v5`), forward-only migrations & seeders | `database/migrations/`, `database/seeders/` |
| **Frontend** | React 19, TypeScript, Inertia.js v3, Tailwind CSS v4, shadcn / Base UI, Recharts, TanStack Table & Form | `resources/js/` |
| **Build & Dev** | Vite+ (`vp`), Air (live reload Go server & queue worker), `concurrently` | `package.json`, `.air.toml` |
| **Media & Storage** | `spatie/laravel-medialibrary-go` (avatar & thumbnail) | `repositories/media.go`, `handlers/avatars/` |
| **Queue & Scheduler** | Database queue (`jobs`), scheduled task harian | `jobs/`, `commands/schedule.go` |
| **Testing** | Go feature tests (`tests.New(t)`) + frontend typecheck & linter | `tests/feature/` |

---

## 4. Fitur Bawaan (Built-in Capabilities)

### A. Autentikasi & Keamanan Akun
- **Login, Registrasi, Reset Password, & Verifikasi Email** (`routes/web.go`, `handlers/sessions/`, `handlers/registrations/`, `handlers/passwordresets/`, `handlers/verificationlinks/`).
- **Mode Registrasi Fleksibel** (`AUTH_REGISTRATION`): `open`, `invite` (undangan admin via signed link berlaku 7 hari), atau `closed`.
- **Social Login (OAuth)**: Google, GitHub, dan Microsoft (aktif otomatis jika `*_CLIENT_ID` & `*_CLIENT_SECRET` diisi; menautkan akun berdasarkan email terverifikasi).
- **Two-Factor Authentication (2FA / TOTP)**: Authenticator app + recovery codes (`AUTH_TWO_FACTOR=true`, dilindungi konfirmasi password), serta reset 2FA user oleh admin.
- **Account Security & Session Management**: Melihat daftar perangkat/browser aktif, logout dari semua perangkat lain, ganti password, upload/hapus avatar, serta hapus akun sendiri.
- **Rate Limiting**: Pembatasan request per menit pada login, register, reset password, verifikasi email, 2FA, dan API.

### B. RBAC (Roles & Permissions) & Modul Admin
Dideklarasikan terpusat di `modules/modules.go` dan dijaga oleh middleware `Permission`:
- **Users** (`/setting/users`): CRUD lengkap, soft delete & restore, bulk delete, export CSV, undang user (saat mode `invite`), dan reset 2FA user.
- **Roles** (`/setting/roles`): CRUD role dan pemetaan permission. Role `super-admin` otomatis memiliki semua permission dan dilindungi agar tidak bisa diedit/dihapus serta mencegah penghapusan super-admin terakhir.
- **Permissions** (`/setting/permissions`): CRUD permission. Permission inti dari modul terproteksi (`IsGuarded`) agar tidak terhapus/berubah nama secara tidak sengaja.
- **App Settings** (`/setting/settings`): Pengaturan key-value bertipe (`text`, `boolean`, `number`, `json`) dengan flag `public` agar otomatis dikirim ke frontend (mis. `app_name` untuk mengubah nama aplikasi secara dinamis).
- **Activity Log** (`/setting/activities`): Audit trail otomatis dalam satu transaksi database untuk operasi create/update/delete/restore via repository, plus event autentikasi (login, logout, gagal login, gagal 2FA, perubahan/reset password). Otomatis dipangkas harian untuk data > 90 hari (`activity:prune --days=90`).

### C. Fitur Aplikasi & Ekstensibilitas
- **Dashboard** (`/dashboard`): Statistik ringkas dan daftar aktivitas terbaru yang otomatis menyesuaikan hak akses user yang sedang login.
- **In-App Notifications & Email** (`/notifications`): Inbox notifikasi (lonceng di sidebar) melalui channel `inbox` (`support/inbox`) dan email (`mails/`). Contoh bawaan: notifikasi ke super-admin saat ada pendaftar baru dan notifikasi perubahan password ke user.
- **API Tokens & REST API** (`/settings/api-tokens`, `/api/*`): Pembuatan personal access token dengan scope permission mengikuti hak akses pemiliknya; endpoint awal `/api/version`, `/api/user`, dan `/api/users`.
- **Streaming CSV Export**: Ekspor CSV sesuai filter & urutan aktif, dengan *formula-injection escaping* dan streaming agar hemat memori (`support/csvexport`).
- **Feature Flags**: Siap pakai di `features/features.go` dan dibagikan ke frontend lewat prop `flags`.
- **CRUD Module Generator (`make:module`)**: Perintah CLI `go run . make:module <nama> --fields=... --soft-deletes` untuk menghasilkan model, migration, factory, repository, handler, bulk delete, CSV export, halaman React (Index & Form), feature test, serta registrasi route/sidebar/permission otomatis.

---

## 5. Rencana Pengembangan Produk (Template Brief untuk Diisi)

> Gunakan bagian ini untuk merumuskan aplikasi spesifik yang akan dibangun di atas fondasi Larago.

### 5.1 Identitas Proyek
- **Nama Aplikasi (`APP_NAME`)**: `[Isi nama aplikasi]`
- **Deskripsi Singkat**: `[1–2 kalimat mengenai produk yang dibangun]`
- **Target Pengguna**: `[Misal: Admin Operasional, Tim Finance, Mitra/Klien]`
- **Masalah yang Diselesaikan**: `[Jelaskan pain point utama yang ingin diatasi]`

### 5.2 Modul Bisnis Baru (Kandidat `make:module`)
| Nama Modul | Field Utama (`make:module`) | Soft Delete | Role yang Punya Akses | Catatan Bisnis |
| --- | --- | --- | --- | --- |
| `[contoh: product]` | `name:string,sku:string,stock:integer,active:boolean` | Ya / Tidak | `super-admin`, `[role]` | `[aturan validasi/scope]` |
| `[contoh: order]` | `code:string,notes:text?,total:integer` | Ya | `[role]` | `[status workflow]` |

### 5.3 Kebijakan Akses & Keamanan Target
- **Mode Registrasi (`AUTH_REGISTRATION`)**: `[open / invite / closed]`
- **Wajib Verifikasi Email (`AUTH_VERIFY_EMAIL`)**: `[true / false]`
- **Wajib 2FA (`AUTH_TWO_FACTOR`)**: `[true / false]`
- **Social Login**: `[Google / GitHub / Microsoft / Tidak dipakai]`
- **Daftar Role Target**: `[super-admin, manager, staff, viewer]`

### 5.4 Milestone Implementasi
1. **Fase 1 — Konfigurasi Dasar**: Finalisasi `.env`, branding (`app_name`), role awal, dan kebijakan registrasi/2FA.
2. **Fase 2 — Modul Inti**: Generate modul bisnis via `make:module`, sesuaikan validasi, relasi, dan `Scope` repository (mis. isolasi data per user/tenant).
3. **Fase 3 — Integrasi & Otomasi**: Tambahkan endpoint `/api` tambahan (jika perlu), email/notifikasi kustom, dan scheduled jobs di `commands/schedule.go`.
4. **Fase 4 — Verifikasi & Rilis**: Jalankan `go test ./...`, `go vet ./...`, `npm run types:check`, `npm run check`, dan `npm run build` sebelum deploy.

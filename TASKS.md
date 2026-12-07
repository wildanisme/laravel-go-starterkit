# Starter Kit Laravel for Go — Task Tracker

Status: `[ ]` belum · `[~]` sedang dikerjakan · `[x]` selesai

Setiap fase ditutup dengan: `go vet ./...`, `go test ./...`, `npm run types:check`, `npm run check`, `npm run build`, lalu review oleh Anda sebelum lanjut ke fase berikutnya.

## Progres

| Fase | Judul | Task | Selesai |
|---|---|---|---|
| 0 | Keputusan desain | 6 | 6 |
| 1 | Fondasi data, blameable, audit | 14 | 14 |
| 2 | Autentikasi | 13 | 13 |
| 3 | RBAC (permission per menu) | 10 | 10 |
| 4 | Dynamic menu | 6 | 6 |
| 5 | CRUD admin | 20 | 20 |
| 6 | Profil & polish | 10 | 10 |
| 7 | Menu & Permission terpisah | 6 | 6 |
| 8 | Redesain (Hallmark · Console) | 10 | 10 |
| 9 | Impersonate (khusus super-admin) | 5 | 5 |
| 10 | Secure by design | 8 | 8 |
| 11 | i18n (multi-bahasa) | 12 | 12 |
| 12 | Pengaturan situs & identitas | 8 | 8 |
| 13 | Kerangka situs publik | 8 | 8 |
| 14 | Media library | 7 | 7 |
| **Total** | | **143** | **143 (100%)** |

---

## Fase 0 — Keputusan desain

Diputuskan memakai default yang diajukan, kecuali 0.2 (Roles tanpa soft delete).

- [x] 0.1 Format nama permission: `<menu-key-jamak>.<aksi>`, mis. `users.soft-delete`
- [x] 0.2 Soft delete: Users ya · Roles tidak · Menus ya
- [x] 0.3 Verifikasi email: nanti, di luar scope awal
- [x] 0.4 Registrasi publik: boleh, user baru dapat role `user`
- [x] 0.5 Library ikon: `lucide-vue-next`
- [x] 0.6 Bahasa UI: Inggris

## Fase 1 — Fondasi data, blameable, audit

Migrasi
- [x] 1.1 Tambah ke `users`: `is_active`, `deleted_at`, `created_by`, `updated_by`, `deleted_by`
- [x] 1.2 Tabel `roles` (`name` unik, `label`, blameable, tanpa soft delete)
- [x] 1.3 Tabel `menus` (`parent_id`, `key` unik, `title`, `icon`, `path`, `sort_order`, `is_active`, soft delete, blameable)
- [x] 1.4 Tabel `permissions` (`menu_id` FK cascade, `action`, `name` unik, `label`)
- [x] 1.5 Tabel pivot `permission_role` dan `role_user` (unique index, FK cascade)
- [x] 1.6 Tabel `audit_logs` (`user_id`, `event`, `auditable_type`, `auditable_id`, `old_values` jsonb, `new_values` jsonb, `ip_address`, `user_agent`, `created_at`)

Model
- [x] 1.7 Model `Role`, `Menu`, `Permission`, `AuditLog` + relasi (`belongs_to_many`, `has_many`, `belongs_to`)
- [x] 1.8 Scope soft delete (`WhereNull("deleted_at")`) + aksi `SoftDelete` / `Restore`
- [x] 1.9 Factory untuk setiap model baru

Blameable
- [x] 1.10 Helper `blame.UserID(ctx)` yang aman di request, job, command, dan seeder
- [x] 1.11 Hook `Creating` / `Updating` di model yang blameable

Audit log
- [x] 1.12 Listener generik `model.Created/Updated/Deleted` → `audit_logs` (`ListenAtDispatch`, saring kolom sensitif)
- [x] 1.13 Fungsi `audit.Record(ctx, event, ...)` untuk event non-model (login, logout, restore, sync role)
- [x] 1.14 Test: blameable terisi, audit tercatat beserta old/new values, password tidak ikut tercatat (`blame_test.go`, `audit_test.go`; IP/user agent diuji lewat login di 2.13)

## Fase 2 — Autentikasi

- [x] 2.1 Instal `lucide-vue-next`, buat komponen UI dasar (`Button`, `Input`, `Label`, `Checkbox`, `InputError`)
- [x] 2.2 `GuestLayout` untuk halaman auth
- [x] 2.3 Login (`sessions.Create/Store`), remember me
- [x] 2.4 Rate limit login: 5x/menit per email+IP, hanya untuk percobaan gagal
- [x] 2.5 Tolak user yang `is_active = false` atau sudah dihapus
- [x] 2.6 Logout (`sessions.Destroy`) + `ClearHistory` + `EncryptHistory`
- [x] 2.7 Register (`registrations.Create/Store`) + assign role `user` + rate limit
- [x] 2.8 Lupa password (`passwords`): kirim link + rate limit
- [x] 2.9 Reset password: form, validasi token, cek link kedaluwarsa
- [x] 2.10 `MailAddress()` di model `User`
- [x] 2.11 Halaman `Dashboard` + route bernama `home` dan `dashboard` (`login` dan `password.reset` dibuat di 2.3 dan 2.9)
- [x] 2.12 Shared props `auth.user` + flash `toast`
- [x] 2.13 Test: login sukses/gagal, rate limit, user nonaktif, register, logout, reset password (`login_test.go`, `logout_test.go`, `registration_test.go`, `password_reset_test.go`)

## Fase 3 — RBAC (permission melekat ke menu)

- [x] 3.1 Query `user.Permissions(ctx)`: gabungan permission dari semua role, hanya dari menu aktif dan belum dihapus
- [x] 3.2 Cache permission per request (sekali query per request)
- [x] 3.3 Policy `models.HasPermission("users.create")` + bypass untuk `super-admin`
- [x] 3.4 Middleware route `appmiddleware.Can("users.view")`
- [x] 3.5 Shared prop `auth.permissions` (daftar nama permission)
- [x] 3.6 Composable Vue `useCan()`
- [x] 3.7 Seeder permission: aksi per menu (digabung dengan 4.3, karena permission tidak bisa ada tanpa menu)
- [x] 3.8 Seeder role: `super-admin`, `admin`, `user` + permission-nya
- [x] 3.9 Seeder akun admin awal (`admin@example.com`)
- [x] 3.10 Test: tanpa login → redirect, tanpa izin → 403, dengan izin → OK, menu nonaktif membatalkan izin, super-admin bebas akses

## Fase 4 — Dynamic menu

- [x] 4.1 Aksi `actions.Navigation(ctx, access)`: saring dengan `<key>.view`, grup tampil jika ada anak yang tampil, urut `sort_order`
- [x] 4.2 Shared prop `navigation`
- [x] 4.3 Seeder menu default (Dashboard; Access Management → Users, Roles, Menus; Audit Logs)
- [x] 4.4 `AppLayout`: sidebar dinamis + ikon, topbar, dropdown user, menu aktif ter-highlight, responsif (mobile drawer)
- [x] 4.5 Komponen toast untuk flash message
- [x] 4.6 Test: menu sesuai izin, grup kosong tersembunyi, menu nonaktif tersembunyi (`navigation_test.go`)

## Fase 5 — CRUD admin

Komponen bersama
- [x] 5.1 `DataTable`, `Pagination`, `SearchInput`, `ConfirmDialog`, `Badge`, `Select`

Users
- [x] 5.2 Index: pagination, pencarian, filter role/status
- [x] 5.3 Create / Edit: assign role, aktif/nonaktif
- [x] 5.4 Soft delete + tab Trash + Restore + hapus permanen
- [x] 5.5 Larangan: tidak bisa menghapus/menonaktifkan diri sendiri atau super-admin terakhir; hanya super-admin yang boleh memberi role super-admin atau mengubah akun super-admin
- [x] 5.6 Test endpoint Users (guest, tanpa izin, input invalid, happy path)

Roles
- [x] 5.7 Index + jumlah user per role
- [x] 5.8 Create / Edit dengan matriks menu × aksi
- [x] 5.9 Hapus role (permanen, ditolak jika masih dipakai user); role `super-admin` dikunci
- [x] 5.10 Audit untuk sinkronisasi permission
- [x] 5.11 Test endpoint Roles

Menus
- [x] 5.12 Index berbentuk pohon (parent/child)
- [x] 5.13 Create / Edit: parent, ikon, route, urutan, aktif, daftar aksi (otomatis membuat/menghapus permission)
- [x] 5.14 Pengurutan menu (naik/turun)
- [x] 5.15 Soft delete + Restore
- [x] 5.16 Test endpoint Menus (termasuk sinkronisasi permission)

Audit Logs
- [x] 5.17 Index read-only: filter user, model, event, rentang tanggal
- [x] 5.18 Detail: diff old/new values
- [x] 5.19 Test endpoint Audit Logs
- [x] 5.20 Seeder `demo`: 20 user dummy (4 nonaktif), dilewati di production, aman dijalankan ulang

## Fase 6 — Profil & polish

- [x] 6.1 Profil: ubah nama/email
- [x] 6.2 Ganti password (`auth.UpdatePassword`)
- [x] 6.3 Logout dari perangkat lain
- [x] 6.4 Hapus akun sendiri (konfirmasi password)
- [x] 6.5 Dark mode (toggle + tersimpan)
- [x] 6.6 Halaman error 403/404/419/500 dengan layout yang selaras
- [x] 6.7 Halaman Welcome: link ke Login/Register/Dashboard
- [x] 6.8 Test profil
- [x] 6.9 README: instalasi, `.env` Postgres, migrate, seed, akun default, cara menambah menu dan permission baru
- [x] 6.10 Review akhir: `go vet`, semua test, typecheck, lint, build, uji manual di browser

## Fase 7 — Menu & Permission sebagai fitur terpisah

Permission tetap wajib terikat ke menu halaman (yang punya path); grup tidak punya permission dan tampil otomatis jika ada anak yang tampil.

- [x] 7.1 Seeder: menu `permissions` di bawah Access Control + permission `permissions.view/create/update/delete`; role `admin` tidak mendapat `menus.*` dan `permissions.*`
- [x] 7.2 CRUD Menu tanpa daftar aksi: opsi "buat permission view" saat membuat menu halaman; tolak menjadikan menu ber-permission sebagai grup
- [x] 7.3 CRUD Permission: wajib pilih menu halaman, nama otomatis `<key>.<aksi>`, edit hanya label, hapus permanen dengan jumlah role terdampak, filter per menu + pencarian
- [x] 7.4 Form Role: matriks dikelompokkan per grup; checkbox grup otomatis tercentang/setengah dari anaknya dan mencentang semua anak saat diklik
- [x] 7.5 Test Menus & Permissions diperbarui (test Menus di 7.2, Permissions di 7.3, matriks Role di sini)
- [x] 7.6 README: alur baru menambah menu dan permission

## Fase 8 — Redesain (Hallmark, tema Console) + prefix `/administrator`

- [x] 8.1 Semua halaman admin dan auth di bawah `/administrator/`; path menu tetap relatif, prefix dari satu konstanta lewat shared prop
- [x] 8.2 Registrasi bisa dinyalakan/dimatikan lewat `REGISTRATION_ENABLED`
- [x] 8.3 Token tema Console (graphite + paper), font Host Grotesk + Atkinson Hyperlegible Mono, base CSS
- [x] 8.4 Komponen UI dasar (button, input, select, checkbox, badge, tabel, pagination, dialog, toast)
- [x] 8.5 Shell: sidebar bisa collapse (tersimpan), menu tree dengan grup buka/tutup, drawer mobile
- [x] 8.6 Halaman auth + GuestLayout
- [x] 8.7 Users dan Roles
- [x] 8.8 Menus, Permissions, dan Audit Logs
- [x] 8.9 Dashboard, Profile, Error, Welcome
- [x] 8.10 Sweep: sloplint, test, typecheck, build, cek browser, README

## Fase 9 — Impersonate (khusus super-admin)

- [x] 9.1 Mulai dan berhenti impersonate: hanya super-admin, target aktif, bukan diri sendiri, bukan super-admin; shared prop `auth.impersonator`
- [x] 9.2 Audit: kolom `impersonator_id`, event `impersonation-started` / `impersonation-ended`
- [x] 9.3 Selama impersonate: blokir ganti password, logout perangkat lain, hapus akun; logout mengembalikan dan mengeluarkan super-admin
- [x] 9.4 UI: tombol Impersonate di Users, banner dengan tombol Stop, "atas nama" di Audit Log
- [x] 9.5 README

## Fase 10 — Secure by design

- [x] 10.1 Manajemen user tanpa eskalasi: hanya kelola user dan beri role yang permission-nya subset dari milik sendiri; akun sendiri hanya lewat Profile
- [x] 10.2 Production tidak pernah dapat akun default; super-admin pertama lewat `admin:create` atau `ADMIN_EMAIL`/`ADMIN_PASSWORD`
- [x] 10.3 Ganti email wajib password saat ini
- [x] 10.4 Registrasi default mati
- [x] 10.5 Batas login per IP; audit `login-failed` dan `password-reset`
- [x] 10.6 Font di-host sendiri; header keamanan dan CSP
- [x] 10.7 Trusted proxy dan panduan konfigurasi production
- [x] 10.8 Hapus `vgpu`; halaman Welcome statis

## Fase 11 — i18n (multi-bahasa)

- [x] 11.1 Spike: pesan validasi framework diterjemahkan di hook `Errors.Render`, dijaga test kelengkapan terhadap kamus framework
- [x] 11.2 Tabel bahasa dan penentuan locale (user, cookie, default)
- [x] 11.3 Translator berlapis: database → file → default → teks asli, dengan cache ber-versi
- [x] 11.4 Kamus frontend dari endpoint ber-versi; teks Vue dipindah ke kamus
- [x] 11.5 Pesan validasi kustom, label field, dan pesan server lain memakai kamus
- [x] 11.6 Switcher bahasa di header admin dan Profile (`users.locale`)
- [x] 11.7 Email dalam bahasa penerima
- [x] 11.8 Field terjemahan (`Translatable`, JSONB) — pertama untuk label menu
- [x] 11.9 Kelola bahasa: tambah, aktifkan, default, urutan
- [x] 11.10 Editor terjemahan: per grup, filter belum diterjemahkan, validasi placeholder
- [x] 11.11 Ekspor/impor JSON terjemahan
- [x] 11.12 Dokumentasi

---

## Fase 12 — Pengaturan situs & identitas

- [x] 12.1 Penyimpanan pengaturan: tabel `settings` (per bagian, JSONB, blame, audit), struct bertipe per bagian, cache ber-versi seperti terjemahan
- [x] 12.2 Halaman Pengaturan Situs di grup Pengaturan, satu tab per bagian, permission `site-settings.<bagian>`
- [x] 12.3 Bagian Umum: nama situs, tagline, deskripsi (bisa diterjemahkan), kontak (email, telepon, alamat)
- [x] 12.4 Bagian Penyimpanan: S3-compatible (endpoint, region, bucket, key, secret terenkripsi, path-style, URL publik), uji koneksi saat simpan; disk media memilih S3 atau lokal
- [x] 12.5 Bagian Identitas: logo terang/gelap, favicon, warna brand; diunggah ke disk media
- [x] 12.6 Bagian Media sosial: tautan profil
- [x] 12.7 Identitas dipakai di panel: nama & logo di sidebar dan halaman masuk, favicon, judul tab, email
- [x] 12.8 Dokumentasi

---

## Fase 13 — Kerangka situs publik

- [x] 13.1 Layout publik (header, navigasi, footer) dan beranda dasar menggantikan Welcome
- [x] 13.2 URL per bahasa: bahasa default di `/`, bahasa lain di `/<kode>/...`; switcher bahasa publik
- [x] 13.3 Tema dari warna brand: palet terang/gelap diturunkan otomatis, kontras dijaga
- [x] 13.4 Menu publik: item (label bisa diterjemahkan, tautan, induk, urutan, aktif) dengan halaman kelola dan permission
- [x] 13.5 SEO: judul, deskripsi, canonical, Open Graph, `hreflang`, `robots.txt`
- [x] 13.6 `sitemap.xml` dengan alternatif per bahasa
- [x] 13.7 SSR untuk halaman publik (`INERTIA_SSR`), halaman 404 publik
- [x] 13.8 Dokumentasi

---

## Fase 14 — Media library

- [x] 14.1 Tabel `media` (disk, path, nama, tipe, ukuran, dimensi, teks alt bisa diterjemahkan, pengunggah) dan model
- [x] 14.2 Unggah media (banyak sekaligus), validasi tipe & ukuran, ke disk media aktif (S3 atau lokal)
- [x] 14.3 Halaman Media: grid, cari, saring tipe, panel detail (alt per bahasa, salin URL), hapus beserta filenya
- [x] 14.4 URL file: URL publik, atau temporary URL bertanda tangan untuk bucket privat
- [x] 14.5 Komponen pemilih media; logo dan favicon dipilih dari media library
- [x] 14.6 Perintah `media:move --to=s3|local` untuk memindahkan file lama, dicatat di audit log
- [x] 14.7 Dokumentasi

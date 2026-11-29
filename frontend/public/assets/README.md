# Aset frontend KevInside

Taruh aset statis di folder ini. File di bawah `public/` disajikan langsung oleh Vite, jadi path URL tidak memakai awalan `/public`.

## Logo

Logo header KevInside dan logo footer Yukiii adalah dua aset yang berbeda. Simpan keduanya, misalnya sebagai `frontend/public/assets/kevinside-logo.svg` dan `frontend/public/assets/yukiii-logo.svg`. Di `src/components/BrandMark.vue`, ganti elemen placeholder dengan elemen gambar yang sesuai:

```html
<img class="brand-logo" src="/assets/kevinside-logo.svg" alt="KevInside" />
```

Untuk logo Yukiii, gunakan `/assets/yukiii-logo.svg` dan `alt="Yukiii"`. Jika aset Anda PNG, sesuaikan ekstensi path-nya.

## Gambar lain

Simpan gambar di `frontend/public/assets/images/`, lalu gunakan URL seperti `/assets/images/nama-file.jpg` pada komponen Vue. Untuk foto yang diunggah pengguna, nantinya gunakan API backend dan MinIO, bukan folder aset ini.

Untuk foto profil pada landing page, simpan gambar di folder `images` tersebut lalu isi `imageSrc` pada `frontend/src/data/profileContent.js`, contohnya `/assets/images/profile-photo.jpg`. Jika `imageSrc` kosong, halaman tetap menampilkan placeholder.

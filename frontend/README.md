# LearnTrace Frontend

React + Vite + Tailwind CSS dengan source JavaScript/JSX.

## Menjalankan

```bash
npm install
npm run dev
```

## Pratinjau komponen

Halaman `src/pages/UiPreview.jsx` menampilkan seluruh komponen, varian, dan state M0-13. Halaman ini aktif saat development, atau saat membuka `?preview=1`. Halaman tersebut bukan rute produksi dan perlu dipindahkan ke route khusus development ketika router ditambahkan.

## Skrip

- `npm run dev` — menjalankan Vite
- `npm run build` — build produksi
- `npm run lint` — menjalankan Oxlint
- `npm run preview` — melihat hasil build

## Token desain

Semua token warna, font, ukuran teks, radius, tinggi input, bayangan, dan z-index didefinisikan di `tailwind.config.js`. Warna utama LearnTrace adalah `#153b2e` dan `#176b4a`; heading memakai Manrope dan body memakai DM Sans.

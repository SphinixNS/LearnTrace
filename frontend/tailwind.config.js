// Token warna, font, ukuran, dan bayangan untuk komponen LearnTrace.
// Nilai warna mengikuti palet desain LearnTrace (figma make) agar hasil slicing identik.
/** @type {import('tailwindcss').Config} */
export default {
  content: ['./index.html', './src/**/*.{js,jsx,ts,tsx}'],
  theme: {
    extend: {
      colors: {
        brand: {
          DEFAULT: '#176b4a',
          dark: '#153b2e',
          darker: '#0f2a21',
          hover: '#10563b',
          soft: '#e7f2ec',
          softer: '#f1f8f4',
        },
        page: '#f5f7f5',
        surface: '#ffffff',
        line: '#dfe6e2',
        ink: '#17241f',
        muted: '#697871',
        dark: '#153b2e',
        // Tone indikator & status dari design (badge-blue, badge-purple, dst.).
        blue: {
          DEFAULT: '#356987',
          soft: '#e7f0f5',
        },
        purple: {
          DEFAULT: '#67558b',
          soft: '#efeaf6',
        },
        amber: {
          DEFAULT: '#95611c',
          soft: '#faf0dc',
        },
        pink: {
          DEFAULT: '#9b4660',
          soft: '#f7e6eb',
        },
        danger: {
          DEFAULT: '#a6463f',
          dark: '#8f1c12',
          soft: '#fdf2f4',
        },
        info: {
          DEFAULT: '#1a63c2',
          soft: '#eff6ff',
        },
        warning: {
          DEFAULT: '#92400e',
          soft: '#fef3c7',
        },
        success: {
          DEFAULT: '#1f7a4d',
          soft: '#ecfdf3',
        },
        closed: {
          DEFAULT: '#59616e',
          soft: '#f3f4f6',
        },
        level: {
          low: {
            DEFAULT: '#1f7a4d',
            soft: '#ecfdf3',
          },
          mid: {
            DEFAULT: '#92400e',
            soft: '#fef3c7',
          },
          high: {
            DEFAULT: '#b4233a',
            soft: '#fdf2f4',
          },
        },
      },
      fontFamily: {
        heading: ['"Manrope Variable"', 'Manrope', 'ui-sans-serif', 'system-ui', 'sans-serif'],
        body: ['"DM Sans Variable"', '"DM Sans"', 'ui-sans-serif', 'system-ui', 'sans-serif'],
        sans: ['"DM Sans Variable"', '"DM Sans"', 'ui-sans-serif', 'system-ui', 'sans-serif'],
      },
      fontSize: {
        display: ['5rem', { lineHeight: '1.05', letterSpacing: '-0.035em' }],
        h1: ['3rem', { lineHeight: '1.15', letterSpacing: '-0.025em' }],
        h2: ['2rem', { lineHeight: '1.2', letterSpacing: '-0.02em' }],
        h3: ['1.5rem', { lineHeight: '1.3', letterSpacing: '-0.015em' }],
        body: ['1rem', { lineHeight: '1.6' }],
        small: ['0.875rem', { lineHeight: '1.5' }],
        caption: ['0.75rem', { lineHeight: '1.4' }],
      },
      borderRadius: {
        card: '1rem',
        control: '0.75rem',
      },
      height: {
        input: '3.5rem',
      },
      minHeight: {
        textarea: '7rem',
        stat: '8.25rem',
      },
      maxHeight: {
        // PERKIRAAN: batas tinggi dialog di layar pendek.
        modal: '92vh',
      },
      boxShadow: {
        // PERKIRAAN: bayangan kartu sengaja sangat tipis.
        card: '0 1px 2px 0 rgb(21 59 46 / 0.04)',
        modal: '0 16px 40px -16px rgb(21 59 46 / 0.18)', // PERKIRAAN.
        panel: '0 16px 40px rgba(21, 59, 46, 0.1)',
      },
      zIndex: {
        modal: '50',
        toast: '60',
      },
    },
  },
  plugins: [],
}

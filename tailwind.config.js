/** @type {import('tailwindcss').Config} */
module.exports = {
  content: [
    "./assets/src/js/**/*.{js,jsx}",
    "./assets/public/index.html",
  ],
  theme: {
    extend: {
      maxWidth: {
        'modal-sm': 'clamp(20rem, 28vw, 28rem)',
        'modal-md': 'clamp(26rem, 38vw, 42rem)',
      },
      animation: {
        'fade-in': 'fadeIn 0.2s ease-out forwards',
        'modal-backdrop': 'modalBackdrop 0.18s cubic-bezier(0.16,1,0.3,1) forwards',
        'modal-pop': 'modalPop 0.22s cubic-bezier(0.34,1.56,0.64,1) forwards',
      },
      keyframes: {
        fadeIn: {
          '0%': { opacity: '0' },
          '100%': { opacity: '1' },
        },
        modalBackdrop: {
          '0%': { opacity: '0' },
          '100%': { opacity: '1' },
        },
        modalPop: {
          '0%': { opacity: '0', transform: 'scale(0.96) translateY(6px)' },
          '100%': { opacity: '1', transform: 'scale(1) translateY(0)' },
        },
      },
    },
  },
  plugins: [],
};
/** @type {import('tailwindcss').Config} */
export default {
  content: ['./index.html', './src/**/*.{ts,tsx}'],
  theme: {
    extend: {
      colors: {
        sidebar: {
          bg: '#1a1d21',
          hover: '#27292d',
          active: '#1164a3',
          text: '#d1d2d3',
          muted: '#9b9c9d',
        },
        surface: {
          DEFAULT: '#ffffff',
          raised: '#f8f8f8',
        },
      },
      fontFamily: {
        sans: [
          'Lato',
          '-apple-system',
          'BlinkMacSystemFont',
          'Segoe UI',
          'Helvetica',
          'Arial',
          'sans-serif',
        ],
      },
      keyframes: {
        'fade-in': {
          from: { opacity: '0', transform: 'translateY(4px)' },
          to: { opacity: '1', transform: 'translateY(0)' },
        },
        'typing-bounce': {
          '0%, 80%, 100%': { transform: 'scale(0.6)', opacity: '0.4' },
          '40%': { transform: 'scale(1)', opacity: '1' },
        },
      },
      animation: {
        'fade-in': 'fade-in 120ms ease-out',
        'typing-1': 'typing-bounce 1.2s ease-in-out infinite 0ms',
        'typing-2': 'typing-bounce 1.2s ease-in-out infinite 160ms',
        'typing-3': 'typing-bounce 1.2s ease-in-out infinite 320ms',
      },
    },
  },
  plugins: [],
}

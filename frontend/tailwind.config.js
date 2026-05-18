/** @type {import('tailwindcss').Config} */
export default {
  content: ["./index.html", "./src/**/*.{ts,tsx}"],
  theme: {
    extend: {
      colors: {
        brand: {
          50: "#ecf6ff",
          100: "#d4eaff",
          200: "#a9d5ff",
          400: "#1e90ff",
          500: "#0a73e0",
          600: "#055bb6",
          700: "#054789",
          800: "#072e58",
          900: "#0b1d36",
        },
      },
      fontFamily: {
        sans: ["Inter", "system-ui", "sans-serif"],
      },
    },
  },
  plugins: [],
};

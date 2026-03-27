/** @type {import('tailwindcss').Config} */
export default {
  content: ["./index.html", "./src/**/*.{js,ts,jsx,tsx}"],
  theme: {
    extend: {
      colors: {
        budgie: {
          50: "#effef7",
          100: "#d9ffed",
          200: "#b5fde0",
          300: "#7cfacc",
          400: "#3bf0af",
          500: "#14d894",
          600: "#09b379",
          700: "#0b8f63",
          800: "#0e7050",
          900: "#0e5c43",
          950: "#013326",
        },
      },
    },
  },
  plugins: [],
};

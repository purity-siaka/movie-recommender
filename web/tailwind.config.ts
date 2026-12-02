import type { Config } from "tailwindcss";

const config: Config = {
  content: ["./app/**/*.{ts,tsx}", "./components/**/*.{ts,tsx}"],
  theme: {
    extend: {
      colors: {
        ink: "#10100f",
        paper: "#f4f0e9",
        lime: "#d4f36a",
      },
    },
  },
  plugins: [],
};

export default config;

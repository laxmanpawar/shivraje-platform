import { useState } from "react";

export type Theme = "blue" | "pink";

const THEME_KEY = "admin-web-theme";

export function getTheme(): Theme {
  return localStorage.getItem(THEME_KEY) === "blue" ? "blue" : "pink";
}

export function applyTheme(theme: Theme) {
  document.documentElement.dataset.theme = theme;
  localStorage.setItem(THEME_KEY, theme);
}

export function useTheme() {
  const [theme, setTheme] = useState<Theme>(getTheme);

  function toggleTheme() {
    const nextTheme = theme === "pink" ? "blue" : "pink";
    applyTheme(nextTheme);
    setTheme(nextTheme);
  }

  return { theme, toggleTheme };
}

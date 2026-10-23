import { useState } from "react";

export const themes = [
  { value: "blue", label: "Blue" },
  { value: "pink", label: "Pink" },
] as const;

export type Theme = (typeof themes)[number]["value"];

const THEME_KEY = "admin-web-theme";

export function isTheme(value: string): value is Theme {
  return themes.some((theme) => theme.value === value);
}

export function getTheme(): Theme {
  const savedTheme = localStorage.getItem(THEME_KEY);
  return savedTheme && isTheme(savedTheme) ? savedTheme : "blue";
}

export function applyTheme(theme: Theme) {
  document.documentElement.dataset.theme = theme;
  localStorage.setItem(THEME_KEY, theme);
}

export function useTheme() {
  const [theme, setTheme] = useState<Theme>(getTheme);

  function selectTheme(nextTheme: Theme) {
    applyTheme(nextTheme);
    setTheme(nextTheme);
  }

  return { theme, selectTheme };
}

import { Button } from "./Button";
import { useTheme } from "../theme";

export function ThemeToggle() {
  const { theme, toggleTheme } = useTheme();
  const nextTheme = theme === "pink" ? "blue" : "pink";

  return (
    <Button
      className="theme-toggle"
      variant="ghost"
      type="button"
      aria-label={`Switch to ${nextTheme} theme`}
      aria-pressed={theme === "pink"}
      onClick={toggleTheme}
    >
      <span className={`theme-swatch theme-swatch-${nextTheme}`} aria-hidden="true" />
      <span>{nextTheme === "pink" ? "Pink theme" : "Blue theme"}</span>
    </Button>
  );
}

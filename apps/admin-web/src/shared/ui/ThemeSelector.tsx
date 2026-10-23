import { isTheme, themes, useTheme } from "../theme";
import { Field, Select } from "./Field";

export function ThemeSelector() {
  const { theme, selectTheme } = useTheme();

  return (
    <Field label="Color theme">
      <Select
        value={theme}
        onChange={(event) => {
          if (isTheme(event.target.value)) {
            selectTheme(event.target.value);
          }
        }}
      >
        {themes.map((option) => (
          <option key={option.value} value={option.value}>
            {option.label}
          </option>
        ))}
      </Select>
    </Field>
  );
}

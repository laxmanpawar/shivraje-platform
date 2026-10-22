import { Card, PageHeader, ThemeToggle } from "../shared/ui";
import { useTheme } from "../shared/theme";

export default function SettingsPage() {
  const { theme } = useTheme();

  return (
    <>
      <PageHeader title="Settings" subtitle="Personalize your admin workspace." />
      <Card title="Appearance">
        <div className="settings-preference">
          <div>
            <strong>Color theme</strong>
            <p className="muted">
              Choose the pink or blue color palette. Your selection is saved in this browser.
            </p>
            <span className="settings-current">Current theme: {theme}</span>
          </div>
          <ThemeToggle />
        </div>
      </Card>
    </>
  );
}

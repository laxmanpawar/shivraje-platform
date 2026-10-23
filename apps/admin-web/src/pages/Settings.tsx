import { Card, PageHeader, ThemeSelector } from "../shared/ui";

export default function SettingsPage() {
  return (
    <>
      <PageHeader title="Settings" subtitle="Personalize your admin workspace." />
      <Card title="Appearance">
        <div className="settings-preference">
          <div>
            <strong>Choose a color theme</strong>
            <p className="muted">
              Your selection is saved in this browser.
            </p>
          </div>
          <ThemeSelector />
        </div>
      </Card>
    </>
  );
}

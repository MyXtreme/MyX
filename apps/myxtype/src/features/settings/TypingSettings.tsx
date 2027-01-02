import { SettingRow, SettingsSection } from "@myx/shell";
import { NumberField, Select, Toggle } from "@myx/ui";
import { useTypingSettings } from "./useTypingSettings";

/** MyXtype's sections of the shared settings overlay. */
export function TypingSettings() {
  const { text, session, races, results } = useTypingSettings();

  return (
    <>
      <SettingsSection title="Text">
        <SettingRow name="Font size">
          <Select label="Font size" {...text.fontSize} />
        </SettingRow>
        <SettingRow name="Visible lines">
          <Select label="Visible lines" {...text.visibleLines} />
        </SettingRow>
        <SettingRow name="Caret motion" hint="Instant, a slide on the line, or everywhere">
          <Select label="Caret motion" {...text.caretMotion} />
        </SettingRow>
        <SettingRow
          name="Start-line animation"
          hint="Underlines the first line before you start"
        >
          <Toggle label="Start-line animation" {...text.startLineCue} />
        </SettingRow>
        <SettingRow name="Progress" hint="Time or words left while typing">
          <Select label="Progress" {...text.progress} />
        </SettingRow>
      </SettingsSection>

      <SettingsSection title="Session">
        {session.activity && (
          <SettingRow name="Activity">
            <Select label="Activity" {...session.activity} />
          </SettingRow>
        )}
        <SettingRow name="Length">
          <Select label="Length" {...session.length} />
        </SettingRow>
        {session.customLengths.map(({ name, hint, ...field }) => (
          <SettingRow key={name} name={name} hint={hint}>
            <NumberField label={name} placeholder="none" {...field} />
          </SettingRow>
        ))}
        {session.modifiers.map((modifier) => (
          <SettingRow key={modifier.key} name={modifier.label}>
            <Toggle
              label={modifier.label}
              checked={modifier.checked}
              onChange={modifier.onChange}
            />
          </SettingRow>
        ))}
        {session.onScreenKeyboard && (
          <SettingRow
            name="On-screen keyboard"
            hint="Adds a button that opens it on a touch screen. This device only"
          >
            <Toggle label="On-screen keyboard" {...session.onScreenKeyboard} />
          </SettingRow>
        )}
        <SettingRow name="Restart key" hint="Drops a running test for a new one">
          <Select label="Restart key" {...session.restartKey} />
        </SettingRow>
      </SettingsSection>

      <SettingsSection title="Live races">
        <SettingRow name="Others' carets" hint="Shows in the text where they are">
          <Toggle label="Others' carets" {...races.rivalCarets} />
        </SettingRow>
        {races.sharedRuns && (
          <SettingRow
            name="Let others race my runs"
            hint="When nobody else is there. They see your username"
          >
            <Toggle label="Let others race my runs" {...races.sharedRuns} />
          </SettingRow>
        )}
      </SettingsSection>

      <SettingsSection title="Results">
        <SettingRow
          name="Rolling speed window"
          hint="Changes the graph's rolling speed line"
        >
          <Select label="Rolling speed window" {...results.rollingWindow} />
        </SettingRow>
        <SettingRow
          name="Burst speed window"
          hint="Changes the graph's burst speed line"
        >
          <Select label="Burst speed window" {...results.burstWindow} />
        </SettingRow>
      </SettingsSection>
    </>
  );
}

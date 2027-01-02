import { useGetMeQuery } from "@myx/shell";
import { TEST_LENGTHS } from "@myx/typing-core";
import {
  useGetTypingSettingsQuery,
  useUpdateTypingSettingsMutation,
} from "../../store/api";
import {
  DIFFICULTY_LABELS,
  HAS_ACTIVITY_CHOICE,
  activityDefinition,
  type DifficultyKey,
} from "../activities/activities";
import { useAppDispatch, useAppSelector } from "../../store/hooks";
import {
  caretMotionChanged,
  customLengthChanged,
  difficultyChanged,
  durationChosen,
  progressStyleChanged,
  restartKeyChanged,
  rivalCaretsChanged,
  selectCustomLengths,
  selectRestartKey,
  selectResultsConfig,
  selectRivalCarets,
  selectTypingAppearance,
  selectTypingConfig,
  speedWindowsChanged,
  startLineCueChanged,
  visibleLinesChanged,
  wordRangeChosen,
} from "../session/preferences/typingPrefsSlice";
import { useFontSize } from "../session/text/useFontSize";
import { useOnScreenKeyboard } from "../session/touch/useOnScreenKeyboard";
import { activityChanged, selectActivity } from "../session/state/sessionSlice";
import {
  ACTIVITY_GROUPS,
  BURST_WINDOWS_SEC,
  CARET_MOTION_GROUPS,
  CUSTOM_LENGTHS,
  FONT_SIZE_GROUPS,
  PROGRESS_GROUPS,
  RESTART_KEY_GROUPS,
  ROLLING_WINDOWS_SEC,
  VISIBLE_LINE_GROUPS,
  customLengthHint,
  lengthChoice,
  lengthGroups,
  parseLengthChoice,
  secondsGroups,
} from "./typingSettingsOptions";

export interface TypingModifierSetting {
  key: DifficultyKey;
  label: string;
  checked: boolean;
  onChange: (checked: boolean) => void;
}

/**
 * Whether others may race the user's earlier runs. The server decides by it, so
 * it is kept there and not among the preferences; null until it is known.
 */
function useSharedRuns() {
  const { data: user } = useGetMeQuery();
  const { data: settings } = useGetTypingSettingsQuery(undefined, { skip: !user });
  const [update] = useUpdateTypingSettingsMutation();
  if (!user || !settings) return null;
  return {
    checked: settings.recordings,
    onChange: (recordings: boolean) => void update({ recordings }),
  };
}

/**
 * MyXtype's sections of the settings overlay. They read and change the
 * typing slices only (typingPrefs, typingDevice, the session's activity), never another
 * app's or the shell's.
 */
export function useTypingSettings() {
  const dispatch = useAppDispatch();
  const appearance = useAppSelector(selectTypingAppearance);
  const { fontSize, onChange: onFontSizeChange } = useFontSize();
  const config = useAppSelector(selectTypingConfig);
  const custom = useAppSelector(selectCustomLengths);
  const { windows } = useAppSelector(selectResultsConfig).speed;
  const restartKey = useAppSelector(selectRestartKey);
  const rivalCarets = useAppSelector(selectRivalCarets);
  const sharedRuns = useSharedRuns();
  const keyboard = useOnScreenKeyboard();
  const activityId = useAppSelector(selectActivity);
  const activity = activityDefinition(activityId);

  const modifiers: TypingModifierSetting[] = activity.difficulty.map((key) => ({
    key,
    label: DIFFICULTY_LABELS[key],
    checked: config.difficulty[key],
    onChange: (checked) =>
      dispatch(difficultyChanged({ ...config.difficulty, [key]: checked })),
  }));

  return {
    text: {
      fontSize: {
        value: fontSize,
        groups: FONT_SIZE_GROUPS,
        onChange: onFontSizeChange,
      },
      visibleLines: {
        value: appearance.visibleLines,
        groups: VISIBLE_LINE_GROUPS,
        onChange: (lines: typeof appearance.visibleLines) =>
          dispatch(visibleLinesChanged(lines)),
      },
      caretMotion: {
        value: appearance.caretMotion,
        groups: CARET_MOTION_GROUPS,
        onChange: (motion: typeof appearance.caretMotion) =>
          dispatch(caretMotionChanged(motion)),
      },
      startLineCue: {
        checked: appearance.startLineCue,
        onChange: (on: boolean) => dispatch(startLineCueChanged(on)),
      },
      progress: {
        value: appearance.progress,
        groups: PROGRESS_GROUPS,
        onChange: (style: typeof appearance.progress) =>
          dispatch(progressStyleChanged(style)),
      },
    },
    session: {
      activity: HAS_ACTIVITY_CHOICE
        ? {
            value: activityId,
            groups: ACTIVITY_GROUPS,
            onChange: (id: typeof activityId) => dispatch(activityChanged(id)),
          }
        : null,
      length: {
        value: lengthChoice(config),
        groups: lengthGroups(activity, config, custom),
        onChange: (choice: ReturnType<typeof lengthChoice>) => {
          const { unit, amount } = parseLengthChoice(choice);
          dispatch(unit === "time" ? durationChosen(amount) : wordRangeChosen(amount));
        },
      },
      customLengths: CUSTOM_LENGTHS.map(({ of, name, unit }) => ({
        name,
        hint: customLengthHint(of, unit),
        unit,
        value: custom[of],
        ...TEST_LENGTHS[of],
        onChange: (length: number | null) =>
          dispatch(customLengthChanged({ of, length })),
      })),
      modifiers,
      /** Phones always have it: nothing to choose there. */
      onScreenKeyboard: keyboard.phone
        ? null
        : { checked: keyboard.enabled, onChange: keyboard.onChange },
      restartKey: {
        value: restartKey,
        groups: RESTART_KEY_GROUPS,
        onChange: (key: typeof restartKey) => dispatch(restartKeyChanged(key)),
      },
    },
    races: {
      rivalCarets: {
        checked: rivalCarets,
        onChange: (on: boolean) => dispatch(rivalCaretsChanged(on)),
      },
      sharedRuns,
    },
    results: {
      rollingWindow: {
        value: windows.rollingWindowSec,
        groups: secondsGroups(ROLLING_WINDOWS_SEC, windows.rollingWindowSec),
        onChange: (seconds: number) =>
          dispatch(speedWindowsChanged({ rollingWindowSec: seconds })),
      },
      burstWindow: {
        value: windows.burstWindowSec,
        groups: secondsGroups(BURST_WINDOWS_SEC, windows.burstWindowSec),
        onChange: (seconds: number) =>
          dispatch(speedWindowsChanged({ burstWindowSec: seconds })),
      },
    },
  };
}

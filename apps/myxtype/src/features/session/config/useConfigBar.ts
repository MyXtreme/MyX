import { useRef, useState, type KeyboardEvent } from "react";
import type { TypingActivity } from "@myx/typing-core";
import { useDismiss, useMediaQuery } from "@myx/hooks";
import { selectIsImmersive } from "@myx/shell";
import {
  ACTIVITY_CHOICES,
  DIFFICULTY_LABELS,
  HAS_ACTIVITY_CHOICE,
  activityDefinition,
  activityLabel,
  type DifficultyKey,
} from "../../activities/activities";
import { lengthsToChoose } from "../../activities/lengths";
import { useAppDispatch, useAppSelector } from "../../../store/hooks";
import {
  difficultyChanged,
  durationChosen,
  selectCustomLengths,
  selectTypingConfig,
  wordRangeChosen,
} from "../preferences/typingPrefsSlice";
import { activityChanged, selectActivity } from "../state/sessionSlice";

/** Choices drop down under their button. The same query as in the CSS. */
const NARROW = "(max-width: 1139px)";

/** The settings that open a row of choices beside their button. */
export type ConfigPanel = "activity" | "time" | "words";

export interface ConfigChoice<K extends string | number = string | number> {
  key: K;
  label: string;
  current: boolean;
  onSelect: () => void;
}

export interface ConfigTrigger<K extends string | number = string | number> {
  /** This is the one in effect (the activity, or the way the test ends). */
  chosen: boolean;
  open: boolean;
  onToggle: () => void;
  onClose: () => void;
  choices: ConfigChoice<K>[];
}

export interface ConfigModifier {
  key: DifficultyKey;
  label: string;
  on: boolean;
  /** Touched last: narrow screens name only this one. */
  current: boolean;
  onToggle: () => void;
}

/**
 * The test settings bar, read like a sentence: the activity, how the test
 * ends (time or words), and the text modifiers. Activity, time and words
 * open their choices on click, one at a time; modifiers toggle in place.
 */
export function useConfigBar() {
  const dispatch = useAppDispatch();
  const immersive = useAppSelector(selectIsImmersive);
  const config = useAppSelector(selectTypingConfig);
  const custom = useAppSelector(selectCustomLengths);
  const activityId = useAppSelector(selectActivity);
  const activity = activityDefinition(activityId);

  const [openPanel, setOpenPanel] = useState<ConfigPanel | null>(null);
  const rootRef = useRef<HTMLDivElement>(null);
  const [currentModifier, setCurrentModifier] = useState<DifficultyKey | null>(null);
  const narrow = useMediaQuery(NARROW);
  const close = () => {
    setOpenPanel(null);
    setCurrentModifier(null);
  };

  // Typing hides the bar; it comes back closed.
  const [wasImmersive, setWasImmersive] = useState(immersive);
  if (immersive !== wasImmersive) {
    setWasImmersive(immersive);
    if (immersive) close();
  }

  useDismiss(rootRef, openPanel !== null || currentModifier !== null, close);

  const onKeyDown = (event: KeyboardEvent<HTMLDivElement>) => {
    if (event.key === "Escape" && openPanel !== null) {
      event.stopPropagation();
      close();
    }
  };

  /** `onOpen` runs as the panel opens (not as it closes). */
  const panel = (id: ConfigPanel, onOpen?: () => void) => ({
    open: openPanel === id,
    onToggle: () => {
      if (openPanel !== id) onOpen?.();
      setOpenPanel(openPanel === id ? null : id);
      setCurrentModifier(null);
    },
    onClose: close,
  });

  const timed = config.completeOn === "timeEnd";

  const activityTrigger: ConfigTrigger<TypingActivity> & {
    id: TypingActivity;
    label: string;
    /** Whether there is another one to pick. */
    hasChoice: boolean;
  } = {
    id: activityId,
    label: activityLabel(activityId),
    hasChoice: HAS_ACTIVITY_CHOICE,
    chosen: true,
    ...panel("activity"),
    choices: ACTIVITY_CHOICES.map(({ id, label }) => ({
      key: id,
      label,
      current: id === activityId,
      onSelect: () => dispatch(activityChanged(id)),
    })),
  };

  const time: ConfigTrigger<number> & { value: number } = {
    value: config.duration,
    chosen: timed,
    // Clicking Time switches the test to timed right away, with the saved
    // (or default) duration; the choices are there to change it.
    ...panel("time", () => {
      if (!timed) dispatch(durationChosen(config.duration));
    }),
    choices: lengthsToChoose(
      activity.durations,
      custom.duration,
      config.duration,
    ).map((seconds) => ({
      key: seconds,
      label: String(seconds),
      current: timed && config.duration === seconds,
      onSelect: () => dispatch(durationChosen(seconds)),
    })),
  };

  const words: ConfigTrigger<number> & { value: number } = {
    value: config.wordRange,
    chosen: !timed,
    ...panel("words", () => {
      if (timed) dispatch(wordRangeChosen(config.wordRange));
    }),
    choices: lengthsToChoose(
      activity.wordRanges,
      custom.wordRange,
      config.wordRange,
    ).map((count) => ({
      key: count,
      label: String(count),
      current: !timed && config.wordRange === count,
      onSelect: () => dispatch(wordRangeChosen(count)),
    })),
  };

  const modifiers: ConfigModifier[] = activity.difficulty.map((key) => ({
    key,
    label: DIFFICULTY_LABELS[key],
    on: config.difficulty[key],
    current: currentModifier === key,
    onToggle: () => {
      setCurrentModifier(key);
      // Beside the button, an open row stays: closing it would move this one.
      if (narrow) setOpenPanel(null);
      dispatch(
        difficultyChanged({
          ...config.difficulty,
          [key]: !config.difficulty[key],
        }),
      );
    },
  }));

  return {
    immersive,
    rootProps: { ref: rootRef, onKeyDown },
    activity: activityTrigger,
    time,
    words,
    modifiers,
  };
}

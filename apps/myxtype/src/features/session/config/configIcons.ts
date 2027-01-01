import {
  AtSign,
  CaseUpper,
  Flag,
  Gauge,
  Hash,
  type LucideIcon,
} from "lucide-react";
import type { TypingActivity } from "@myx/typing-core";
import type { DifficultyKey } from "../../activities/activities";

export const ACTIVITY_ICONS: Record<TypingActivity, LucideIcon> = {
  measure: Gauge,
  compete: Flag,
  // TODO: with the activities themselves
  // practice: Target,
  // explore: Compass,
};

export const MODIFIER_ICONS: Record<DifficultyKey, LucideIcon> = {
  punctuation: AtSign,
  numbers: Hash,
  uppercase: CaseUpper,
};

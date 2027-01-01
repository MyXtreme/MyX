import type { FontSize } from "../preferences/typingPrefsSlice";

/**
 * The line height per font-size preference; the font is always 1.5× smaller
 * (typing-text.module.css). Short windows shrink both to fit.
 */
export const FONT_LINE_HEIGHTS: Record<FontSize, string> = {
  small: "3.75rem",
  medium: "4.5rem",
  large: "6rem",
  xlarge: "7.5rem",
};

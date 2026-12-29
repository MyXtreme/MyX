import { useMediaQuery } from "@myx/hooks";
import { useAppDispatch, useAppSelector } from "../../../store/hooks";
import {
  fontSizeChanged,
  selectTypingAppearance,
  smallScreenFontSizeChanged,
  type FontSize,
} from "../preferences/typingPrefsSlice";

/** A phone, either way up. The same query as in styles/typing-tokens.css. */
const SMALL_SCREEN = "(max-width: 719px), (max-height: 500px)";

/**
 * The test text's size on this screen. Small screens keep a size of their
 * own, so a synced account doesn't bring the laptop's to the phone.
 */
export function useFontSize() {
  const dispatch = useAppDispatch();
  const small = useMediaQuery(SMALL_SCREEN);
  const { fontSize, smallScreenFontSize } = useAppSelector(selectTypingAppearance);
  return {
    fontSize: small ? smallScreenFontSize : fontSize,
    onChange: (size: FontSize) =>
      dispatch(small ? smallScreenFontSizeChanged(size) : fontSizeChanged(size)),
  };
}

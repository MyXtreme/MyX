import { useMediaQuery } from "@myx/hooks";
import { useAppDispatch, useAppSelector } from "../../../store/hooks";
import { onScreenKeyboardChanged, selectOnScreenKeyboard } from "./typingDeviceSlice";

/** Any touch at all: with a trackpad or a pen, touch is not the main pointer. */
const TOUCH = "(any-pointer: coarse)";
/** A phone, either way up. The same sizes as in styles/typing-tokens.css. */
const SMALL_SCREEN = "(max-width: 719px), (max-height: 500px)";
/** Up to a tablet on its side; some of them do not report their touch. */
const TABLET_SIZED = "(max-width: 1139px)";

/**
 * Who is offered the on-screen keyboard. No page can tell whether a real one
 * is attached, so only phones get it unasked; elsewhere the user turns it on
 * for the device, and tablets are told that they can.
 */
export function useOnScreenKeyboard() {
  const dispatch = useAppDispatch();
  const chosen = useAppSelector(selectOnScreenKeyboard);
  const touch = useMediaQuery(TOUCH);
  const small = useMediaQuery(SMALL_SCREEN);
  const tabletSized = useMediaQuery(TABLET_SIZED);
  const phone = touch && small;
  return {
    phone,
    enabled: phone || chosen,
    /** Worth mentioning that it can be turned on. */
    suggested: !phone && !chosen && (touch || tabletSized),
    onChange: (on: boolean) => dispatch(onScreenKeyboardChanged(on)),
  };
}

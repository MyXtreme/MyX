import { createSlice, type PayloadAction } from "@reduxjs/toolkit";

/** Where these are saved: on this device, never in the account. */
export const TYPING_DEVICE_KEY = "myxtype.device";

/** Choices about the device in hand, which another one should not inherit. */
export interface TypingDeviceState {
  /** Offer the on-screen keyboard. Phones always do. */
  onScreenKeyboard: boolean;
}

const DEFAULT_TYPING_DEVICE: TypingDeviceState = { onScreenKeyboard: false };

export const typingDeviceSlice = createSlice({
  name: "typingDevice",
  initialState: DEFAULT_TYPING_DEVICE,
  reducers: {
    onScreenKeyboardChanged(state, action: PayloadAction<boolean>) {
      state.onScreenKeyboard = action.payload;
    },
  },
});

export const { onScreenKeyboardChanged } = typingDeviceSlice.actions;

export const selectOnScreenKeyboard = (state: {
  typingDevice: TypingDeviceState;
}) => state.typingDevice.onScreenKeyboard;

export const sanitizeTypingDevice = (saved: unknown): TypingDeviceState => ({
  onScreenKeyboard:
    (saved as Partial<TypingDeviceState> | null | undefined)
      ?.onScreenKeyboard === true,
});

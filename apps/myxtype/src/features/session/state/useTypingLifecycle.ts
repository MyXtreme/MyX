import { useAppDispatch, useAppSelector, useAppStore } from "../../../store/hooks";
import { selectStatus, sessionReset } from "./sessionSlice";
import { textConfigChanged } from "./textThunks";

/** The run's status and the ways to start over. */
export function useTypingLifecycle() {
  const dispatch = useAppDispatch();
  const store = useAppStore();
  const status = useAppSelector(selectStatus);

  const reset = (sameText: boolean) => {
    const { session, typingPrefs } = store.getState();
    const { config } = typingPrefs;
    // Settings changed on the results screen need a text of their own.
    const textFits = !textConfigChanged(
      session.session.header.configuration,
      config,
    );
    dispatch(
      sessionReset({ keepText: sameText && textFits, configuration: config }),
    );
  };

  return {
    status,
    /** Same text again, as long as it fits the settings. */
    retry: () => reset(true),
    /** A new text. */
    next: () => reset(false),
    /** Drops the running test for a new one; nothing of it is kept. */
    restart: () => reset(false),
  };
}

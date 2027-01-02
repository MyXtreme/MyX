import { useEffect } from "react";
import { selectOverlayOpen } from "@myx/shell";
import { useAppDispatch, useAppSelector } from "../../../../store/hooks";
import { useRunEngine } from "../../../session/engine/useRunEngine";
import {
  selectSession,
  selectSessionText,
  selectStatus,
  sessionFinished,
  sessionStarted,
} from "../../../session/state/sessionSlice";
import { extendText } from "../../../session/state/textThunks";
import { selectRaceStart } from "../roomSlice";
import { finishInRoom, typeInRoom } from "../roomThunks";

/**
 * A run in a live race: it starts by the server's clock and not with a key, and
 * every key goes to the room as well. The record is the same as any other run's.
 */
export function useRaceEngine() {
  const dispatch = useAppDispatch();
  const status = useAppSelector(selectStatus);
  const config = useAppSelector(selectSession).header.configuration;
  const text = useAppSelector(selectSessionText) ?? "";
  const overlayOpen = useAppSelector(selectOverlayOpen);
  const startAt = useAppSelector(selectRaceStart);

  const { start, ...engine } = useRunEngine({
    text,
    config,
    activity: "compete",
    status,
    away: overlayOpen,
    startsOnLetter: false,
    onStart: () => dispatch(sessionStarted()),
    onKey: typeInRoom,
    onTextLow: () => dispatch(extendText()),
    onFinish: (session) => {
      finishInRoom();
      dispatch(sessionFinished(session));
    },
  });

  // The start moves by a few milliseconds as the clocks are compared again.
  useEffect(() => {
    if (status !== "idle" || startAt === null) return;
    const timer = setTimeout(
      () => start(startAt),
      Math.max(0, startAt - performance.now()),
    );
    return () => clearTimeout(timer);
  }, [status, startAt, start]);

  return { ...engine, text, config, status, startAt };
}

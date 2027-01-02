import { useMemo } from "react";
import { useAppSelector } from "../../../../store/hooks";
import { selectRaceRoom } from "../roomSlice";
import { laneRows } from "./laneModel";

/** Everybody in the room, and how they are doing. */
export function useRaceLanes() {
  const raceRoom = useAppSelector(selectRaceRoom);
  return useMemo(
    () => ({
      rows: laneRows(raceRoom),
      racing: raceRoom.room?.phase === "racing",
    }),
    [raceRoom],
  );
}

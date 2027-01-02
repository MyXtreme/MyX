import { useEffect } from "react";
import { useAppDispatch, useAppStore } from "../../../store/hooks";
import { roomInHash } from "./roomLink";
import { enterRoom } from "./roomThunks";

/** Follows a link to a friend's room: on load, and when one is pasted in. */
export function useRoomLink() {
  const dispatch = useAppDispatch();
  const store = useAppStore();

  useEffect(() => {
    const follow = () => {
      const code = roomInHash(window.location.hash);
      if (code === null) return;
      // The room the user is in puts its own link there.
      if (store.getState().raceRoom.visit?.code === code) return;
      dispatch(enterRoom({ quick: false, code }));
    };
    follow();
    window.addEventListener("hashchange", follow);
    return () => window.removeEventListener("hashchange", follow);
  }, [dispatch, store]);
}

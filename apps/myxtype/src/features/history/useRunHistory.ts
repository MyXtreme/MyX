import { useMemo } from "react";
import { useGetMeQuery } from "@myx/shell";
import { useGetHistoryInfiniteQuery } from "../../store/api";
import { useAppDispatch } from "../../store/hooks";
import { historyDays } from "./historyModel";
import { runOpened } from "./historySlice";

/** The signed-in user's runs, a page at a time. */
export function useRunHistory() {
  const dispatch = useAppDispatch();
  const { data: user } = useGetMeQuery();
  const history = useGetHistoryInfiniteQuery(user?.id ?? "", { skip: !user });
  const { data, isError, isFetching, hasNextPage } = history;

  const days = useMemo(
    () =>
      historyDays(data?.pages.flatMap((page) => page.items) ?? [], new Date()),
    [data],
  );

  return {
    days,
    empty: data !== undefined && days.length === 0,
    failed: isError,
    busy: isFetching,
    /** The next page, or the last request again after it failed. */
    more: isError
      ? { label: "Try again", onClick: () => void history.refetch() }
      : hasNextPage
        ? { label: "Load more", onClick: () => void history.fetchNextPage() }
        : null,
    onOpen: (id: string) => dispatch(runOpened(id)),
  };
}

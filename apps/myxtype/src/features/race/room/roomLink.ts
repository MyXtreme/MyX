/**
 * The room a link leads to: `#race=K7M2QX`. Whether there can be one with that
 * code is for the server to say: half a link should not look like no link.
 */
export const roomInHash = (hash: string): string | null =>
  /^#race=(.+)$/.exec(hash)?.[1].toUpperCase() ?? null;

export const hashOfRoom = (code: string) => `#race=${code}`;

/** What to send to a friend. */
export const roomLink = (code: string, { origin, pathname }: Location) =>
  `${origin}${pathname}${hashOfRoom(code)}`;

import type { ApiSchemas } from "@myx/shell";

/** What goes over the WebSocket of a race room; api/openapi.yaml describes it. */
export type RoomSays = ApiSchemas["RaceServerMessage"];
export type RoomHears = ApiSchemas["RaceClientMessage"];

export type RoomState = ApiSchemas["RaceState"];
export type RoomSetup = ApiSchemas["RaceSetup"];
export type QuoteLength = ApiSchemas["QuoteLength"];
export type RaceOn = ApiSchemas["RaceOn"];
export type Racer = ApiSchemas["Racer"];
export type RaceLane = ApiSchemas["RaceLane"];
export type RacePlace = ApiSchemas["RacePlace"];
export type KeyBatch = ApiSchemas["RaceKeys"];

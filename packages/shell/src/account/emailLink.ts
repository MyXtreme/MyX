import type { EmailLinkView } from "../state/accountSlice";

/** Reads `#verify-email=<token>` or `#reset-password=<token>`. */
export function parseEmailLink(
  hash: string,
): { view: EmailLinkView; token: string } | null {
  const match = /^#(verify-email|reset-password)=(\w+)$/.exec(hash);
  return match && { view: match[1] as EmailLinkView, token: match[2] };
}

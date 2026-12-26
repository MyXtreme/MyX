/**
 * Ref for the field to start in. showModal() moves focus to the element with
 * the `autofocus` attribute, which React's autoFocus prop does not write;
 * focus() covers a form swapped in while the dialog is already open.
 */
export function focusOnOpen(input: HTMLInputElement | null) {
  input?.setAttribute("autofocus", "");
  input?.focus();
}

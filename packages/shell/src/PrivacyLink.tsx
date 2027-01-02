/**
 * The way to what MyX stores about its users. Every app serves that page at this
 * address (apps/myxtype/privacy). It opens beside the app, so that a test or a
 * race goes on.
 */
export function PrivacyLink() {
  return (
    <a href="/privacy/" target="_blank" rel="noopener">
      Privacy
    </a>
  );
}

# Releasing

1. Set the version in `wails.json` (`info.productVersion`). The app, agent and helper all take it from there.
2. Commit, and wait for CI to pass.
3. Tag and push. The tag must match `wails.json`:

   ```bash
   git tag v1.0.0
   ```

   ```bash
   git push origin v1.0.0
   ```

4. The release workflow builds a universal Mac app, a Windows installer and a Linux archive, and puts them in a **draft** release with checksums. Nothing is public yet.
5. Download each one, try it, then publish the draft on GitHub.

To try the packages without releasing anything, run the **Release** workflow by hand from the Actions tab. They are attached to the run.

## Signing

The Mac build has an ad-hoc signature only. Someone who downloads it has to allow it under System Settings → Privacy & Security. To avoid that, sign with a Developer ID certificate and notarize, which needs an Apple Developer account. The Windows installer is unsigned too, so SmartScreen may warn.

The agent and helper are compressed inside the app, so sign them in `tools/bundle` before they are packed. Signing the app alone does not cover them.

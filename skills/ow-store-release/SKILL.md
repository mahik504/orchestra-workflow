---
name: ow-store-release
description: Store submission checklist for Google Play, Apple App Store, and Microsoft Store packages. Verifies signing, manifests, assets, and review compliance cleanly.
---

# Store release

Final release readiness gate for native mobile and desktop distributions (`eas-app-stores`, `android`, `ios-native`, Tauri/MSIX). Never claim store publication before verified store confirmation.

## Preconditions

- App compiles for release targets with zero debug keys, dev endpoints, or test flags enabled.
- Privacy policy URL, support contact, and account-deletion flow (if auth exists) are live.

## Procedure

1. **Google Play (AAB / Expo EAS):** verify `applicationId`, incremented `versionCode`, release keystore (never committed), target API level compliance, Data Safety declarations, and feature graphic + tablet/phone screenshots.
2. **Apple App Store (`eas-app-stores` / `xtool`):** verify Bundle ID, incremented build number, `Info.plist` usage descriptions, TestFlight smoke verification, iPhone/iPad screenshot dimensions, and demo login notes for reviewers.
3. **Microsoft Store / Windows (`MSIX`):** verify publisher identity, package manifest capabilities, code signing certificate, and installer uninstall/upgrade path.
4. Run `ow-ship-safe` final check verifying release bundles expose zero secrets or `.env` leaks.

## Output

Store-specific readiness checklist marking verified artifacts (`PASS` vs human-pending items like store console screenshots/submission).

## Verify

Release build artifact exists locally and matches target store signing/manifest constraints; unsubmitted listings are marked `NOT_SUBMITTED`.

## Skip

Skip for pure web deployments (`ow-deploy`) or local dev builds.

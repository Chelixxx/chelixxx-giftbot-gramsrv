# VOLTRA Wallet Android preview

This Android app wraps the standalone wallet UI in a local WebView. It is a visual preview APK only:
- demo balance and sample history are local mock data;
- send/receive buttons do not move funds;
- no VOLTRA login or live wallet API is connected;
- no old Gram balance is imported or migrated.

Build with JDK 17 and Gradle 8.7:
`gradle assembleDebug`

GitHub Actions workflow: `.github/workflows/build-voltra-wallet-apk.yml`.


## Android build update

The native shell uses AndroidX WebKit `WebViewAssetLoader` to serve the bundled wallet UI from the app-assets origin, denies arbitrary navigation and file URL access, and uses edge-to-edge-safe system bar colors with keyboard resize. Version `0.2.0`.

The current APK remains a UI preview. It is not authenticated against the VOLTRA MTProto session and must not be used for real balances or transfers until the server RPC integration and tests are completed.

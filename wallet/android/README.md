# VOLTRA Wallet Android preview

This Android app wraps the standalone wallet UI in a local WebView. It is a visual preview APK only:
- demo balance and sample history are local mock data;
- send/receive buttons do not move funds;
- no VOLTRA login or live wallet API is connected;
- no old Gram balance is imported or migrated.

Build with JDK 17 and Gradle 8.7:
`gradle assembleDebug`

GitHub Actions workflow: `.github/workflows/build-voltra-wallet-apk.yml`.

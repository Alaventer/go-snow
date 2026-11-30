#!/bin/sh
# Build Snow on macOS or Linux. On Windows use build.bat.
set -e
cd "$(dirname "$0")"

command -v go >/dev/null 2>&1 || { echo "Go not found. Install it from https://go.dev/dl"; exit 1; }

case "$(uname -s)" in
Darwin)
	xcode-select -p >/dev/null 2>&1 || { echo "Install Xcode Command Line Tools: xcode-select --install"; exit 1; }
	go build -ldflags="-s -w" -o snow .
	# Wrap into Snow.app: no Dock icon (LSUIElement), double-click to start
	rm -rf Snow.app
	mkdir -p Snow.app/Contents/MacOS
	cp snow Snow.app/Contents/MacOS/snow
	cat > Snow.app/Contents/Info.plist <<'EOF'
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>CFBundleName</key><string>Snow</string>
	<key>CFBundleIdentifier</key><string>com.tsingular.snow</string>
	<key>CFBundleExecutable</key><string>snow</string>
	<key>CFBundlePackageType</key><string>APPL</string>
	<key>CFBundleShortVersionString</key><string>1.0</string>
	<key>LSUIElement</key><true/>
	<key>NSHighResolutionCapable</key><true/>
</dict>
</plist>
EOF
	codesign --force --deep -s - Snow.app >/dev/null 2>&1 || true
	echo "Done: $(pwd)/Snow.app"
	;;
*)
	go build -ldflags="-s -w" -o snow .
	echo "Done: $(pwd)/snow"
	;;
esac

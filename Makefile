.PHONY: app

app:
	go build -o bin/meetrec ./cmd/meetrec
	cd ui && npm ci
	cd ui && node ensure-electron.mjs
	cd ui && CSC_IDENTITY_AUTO_DISCOVERY=false npx electron-builder --mac dir
	rm -rf dist/MeetRec.app
	@set -e; \
	src=$$(find dist/build -type d -name 'MeetRec.app' -print -quit); \
	test -n "$$src"; \
	mv "$$src" dist/MeetRec.app; \
	test -x bin/meetrec; \
	test -d dist/MeetRec.app; \
	test -x dist/MeetRec.app/Contents/Resources/meetrec; \
	test -f dist/MeetRec.app/Contents/Resources/ml/pyproject.toml; \
	test -f dist/MeetRec.app/Contents/Resources/ml/transcribe_probe.py

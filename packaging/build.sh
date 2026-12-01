#!/usr/bin/env bash
set -eu
cd "$(dirname "$0")/.."
mkdir -p dist
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -buildvcs=false -ldflags="-s -w" -o dist/ResponseBase.exe .
makensis -V2 packaging/installer.nsi
python3 - <<'PY'
import zipfile
with zipfile.ZipFile('dist/ResponseBase-Portatil-x64.zip','w',zipfile.ZIP_DEFLATED) as z:
    z.write('dist/ResponseBase.exe','ResponseBase/ResponseBase.exe')
    z.write('README.md','ResponseBase/LEIA-ME.txt')
    z.write('terms/TERMS_OF_USE.txt','ResponseBase/TERMS_OF_USE.txt')
PY

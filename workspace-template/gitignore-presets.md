# Stack `.gitignore` Presets

Curated presets adapted from [`github/gitignore`](https://github.com/github/gitignore) (CC0-1.0) + Orchestra hygiene defaults. Never commit `.env*`, API keys, keystores, or build artifacts.

## Shared Hygiene (Always Include)
```gitignore
.env
.env.*
!.env.example
*.pem
*.key
*.p12
*.jks
.DS_Store
Thumbs.db
desktop.ini
.scratch/
```

## Node / Next.js / TypeScript
```gitignore
node_modules/
.next/
out/
dist/
build/
.turbo/
.vercel/
coverage/
*.tsbuildinfo
playwright-report/
test-results/
```

## Go
```gitignore
bin/
dist/
*.exe
*.test
*.out
coverage.txt
```

## Python / ML
```gitignore
__pycache__/
*.py[cod]
.venv/
venv/
.pytest_cache/
.mypy_cache/
.ruff_cache/
*.egg-info/
dist/
checkpoints/
wandb/
```

## Expo / Android / Swift (iOS)
```gitignore
.expo/
android/app/build/
ios/build/
ios/Pods/
*.apk
*.aab
*.ipa
*.dSYM.zip
.build/
```

New-Item -ItemType Directory -Force cmd/app | Out-Null

New-Item -ItemType Directory -Force internal/config | Out-Null
New-Item -ItemType Directory -Force internal/http/handlers | Out-Null
New-Item -ItemType Directory -Force internal/http/middleware | Out-Null
New-Item -ItemType Directory -Force internal/domain | Out-Null
New-Item -ItemType Directory -Force internal/service | Out-Null
New-Item -ItemType Directory -Force internal/repository | Out-Null
New-Item -ItemType Directory -Force internal/auth | Out-Null

New-Item cmd/app/main.go -ItemType File -Force | Out-Null
New-Item internal/config/config.go -ItemType File -Force | Out-Null
New-Item internal/http/router.go -ItemType File -Force | Out-Null
New-Item internal/http/handlers/auth.go -ItemType File -Force | Out-Null
New-Item internal/http/handlers/crypto.go -ItemType File -Force | Out-Null
New-Item internal/http/middleware/auth.go -ItemType File -Force | Out-Null
New-Item internal/domain/user.go -ItemType File -Force | Out-Null
New-Item internal/domain/crypto.go -ItemType File -Force | Out-Null
New-Item internal/domain/price.go -ItemType File -Force | Out-Null
New-Item internal/service/auth_service.go -ItemType File -Force | Out-Null
New-Item internal/service/crypto_service.go -ItemType File -Force | Out-Null
New-Item internal/service/price_updater.go -ItemType File -Force | Out-Null
New-Item internal/service/coingecko_service.go -ItemType File -Force | Out-Null
New-Item internal/repository/user_repo.go -ItemType File -Force | Out-Null
New-Item internal/repository/crypto_repo.go -ItemType File -Force | Out-Null
New-Item internal/auth/jwt.go -ItemType File -Force | Out-Null
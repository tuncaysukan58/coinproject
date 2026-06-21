#!/bin/sh
set -e

if [ -z "$APP_KEY" ] || [ "$APP_KEY" = "base64:" ]; then
  export APP_KEY="base64:$(php -r 'echo base64_encode(random_bytes(32));')"
  echo "[backend] APP_KEY otomatik uretildi"
fi

mkdir -p storage/logs storage/framework/cache storage/framework/sessions storage/framework/views bootstrap/cache
chmod -R 775 storage bootstrap/cache 2>/dev/null || true

# Dev ortamindan kalan provider onbellegi production'da Pail vb. hatalari verir.
rm -f bootstrap/cache/packages.php bootstrap/cache/services.php bootstrap/cache/config.php

php artisan package:discover --ansi
php artisan config:clear
php artisan migrate --force

if [ "${RUN_SEED:-true}" = "true" ]; then
  php artisan db:seed --force || true
fi

echo "[backend] Panel: http://localhost:8000/admin"
exec php artisan serve --host=0.0.0.0 --port=8000

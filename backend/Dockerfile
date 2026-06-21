FROM composer:2 AS vendor

WORKDIR /app
COPY composer.json composer.lock ./
RUN composer install --no-dev --optimize-autoloader --no-interaction --ignore-platform-reqs --no-scripts

COPY . .
RUN composer dump-autoload --optimize --no-scripts

FROM php:8.2-cli-alpine

RUN apk add --no-cache postgresql-dev icu-dev libzip-dev wget \
    && docker-php-ext-install pdo pdo_pgsql intl zip opcache

WORKDIR /app

COPY --from=vendor /app .

ENV APP_KEY=base64:tpDrbMeELFQ2jvs0RIuSedMPvrtYEcjPTw+bF64IGh4=
ENV APP_ENV=production

RUN rm -f bootstrap/cache/packages.php bootstrap/cache/services.php bootstrap/cache/config.php \
    && php artisan package:discover --ansi \
    && chmod +x /app/docker/entrypoint.sh \
    && mkdir -p storage/logs storage/framework/cache storage/framework/sessions storage/framework/views bootstrap/cache \
    && chmod -R 775 storage bootstrap/cache

EXPOSE 8000

HEALTHCHECK --interval=30s --timeout=10s --retries=5 --start-period=90s \
  CMD wget -qO- http://127.0.0.1:8000/admin/login >/dev/null 2>&1 || exit 1

ENTRYPOINT ["/app/docker/entrypoint.sh"]

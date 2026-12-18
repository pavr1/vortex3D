# Vortex 3D portal: serves the main panel (apps/index.html) and the static apps (merger).
# Build context: the repo root (see docker-compose.yml), because the panel reads ../Logo, ../docs and ../sources.
# Served layout: apps/* at "/", plus /Logo, /docs, /sources, so "../Logo/x" from /index.html resolves to /Logo/x.
FROM nginx:1.27-alpine
COPY portal/nginx.conf /etc/nginx/conf.d/default.conf
COPY apps/ /usr/share/nginx/html/
COPY Logo/ /usr/share/nginx/html/Logo/
COPY docs/ /usr/share/nginx/html/docs/
COPY sources/ /usr/share/nginx/html/sources/

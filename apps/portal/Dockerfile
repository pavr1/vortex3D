# Vortex 3D portal: serves the main panel (apps/index.html) and the static apps (merger).
# Build context: the apps/ folder (see docker-compose.yml). Apps with a backend run in their own containers.
FROM nginx:1.27-alpine
COPY portal/nginx.conf /etc/nginx/conf.d/default.conf
COPY . /usr/share/nginx/html/
RUN rm -rf /usr/share/nginx/html/portal   # only needed to build the image

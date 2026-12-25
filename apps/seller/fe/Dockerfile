FROM nginx:1.27-alpine
COPY nginx/default.conf.template /etc/nginx/templates/default.conf.template
COPY index.html app.js chat.js /usr/share/nginx/html/
COPY img/ /usr/share/nginx/html/img/
COPY Logo/ /usr/share/nginx/html/Logo/
ENV API_UPSTREAM=http://api:8080

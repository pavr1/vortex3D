FROM nginx:1.27-alpine
COPY nginx/default.conf.template /etc/nginx/templates/default.conf.template
COPY nginx/security-headers.conf /etc/nginx/snippets/security-headers.conf
COPY index.html app.js admin.html admin.js /usr/share/nginx/html/
COPY img/ /usr/share/nginx/html/img/
COPY Logo/ /usr/share/nginx/html/Logo/
ENV API_UPSTREAM=http://api:8080

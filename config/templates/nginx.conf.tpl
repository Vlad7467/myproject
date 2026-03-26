server {
    listen 80;
    server_name {{.Domain}};
    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }
}

server {
    listen 443 ssl;
    server_name {{.Domain}};
    ssl_certificate /etc/nginx/ssl/{{.Domain}}.crt;
    ssl_certificate_key /etc/nginx/ssl/{{.Domain}}.key;
    location / {
        proxy_pass http://127.0.0.1:8443;
    }
}

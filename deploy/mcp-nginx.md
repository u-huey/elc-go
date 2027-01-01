# nginx cho mcp.dienmayelc.com.vn

DNS: bản ghi wildcard sẵn có trên Cloudflare đã trỏ về VPS. Đường mở: `/mcp`, `/oauth/`, `/.well-known/oauth-*`. Còn lại 404.

## Cài lần đầu (trên VPS, trong `/var/www/elc-go`)

Chạy trong `bash`. Nếu `nginx -t` báo lỗi: xoá ngay symlink vừa tạo, để lần reload sau (kể cả gia hạn chứng chỉ web chính) không hỏng.

```sh
set -e
mkdir -p /root/backups
ls /etc/letsencrypt/options-ssl-nginx.conf /etc/letsencrypt/ssl-dhparams.pem
nginx -T | grep 'listen.*443'
cp -a /etc/nginx /root/backups/nginx-$(date +%Y%m%d-%H%M%S)
mkdir -p /var/www/certbot
sed -n '/^server/,/^}/{p;/^}/q;}' deploy/nginx/mcp.dienmayelc.com.vn > /etc/nginx/sites-available/mcp.dienmayelc.com.vn
ln -s ../sites-available/mcp.dienmayelc.com.vn /etc/nginx/sites-enabled/
nginx -t && systemctl reload nginx
certbot certonly --webroot -w /var/www/certbot -d mcp.dienmayelc.com.vn --deploy-hook 'systemctl reload nginx'
cp deploy/nginx/mcp.dienmayelc.com.vn /etc/nginx/sites-available/
nginx -t && systemctl reload nginx
```

Kiểm: `https://dienmayelc.com.vn/` trả 200, `https://mcp.dienmayelc.com.vn/brands` trả 404.

## Cập nhật cấu hình đã cài

```sh
set -e
cp /etc/nginx/sites-available/mcp.dienmayelc.com.vn /root/backups/mcp.prev
cp deploy/nginx/mcp.dienmayelc.com.vn /etc/nginx/sites-available/
nginx -t && systemctl reload nginx
```

`nginx -t` lỗi thì chép `/root/backups/mcp.prev` về chỗ cũ.

## Lùi

```sh
rm /etc/nginx/sites-enabled/mcp.dienmayelc.com.vn && nginx -t && systemctl reload nginx
```

Từ khi code MCP đã gộp (#246), tắt riêng MCP mà giữ nginx: đặt biến repo `MCP_ENABLED=false` rồi chạy lại Deploy.

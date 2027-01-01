# nginx cho mcp.dienmayelc.com.vn

DNS: bản ghi wildcard sẵn có trên Cloudflare đã trỏ về VPS. Đường mở: `/mcp`, `/oauth/`, `/.well-known/oauth-*`. Còn lại 404.

## Cài lần đầu (trên VPS, trong `/var/www/elc-go`)

```sh
cp -a /etc/nginx /root/backups/nginx-$(date +%Y%m%d-%H%M%S)
mkdir -p /var/www/certbot
sed -n '1,/^}/p' deploy/nginx/mcp.dienmayelc.com.vn > /etc/nginx/sites-available/mcp.dienmayelc.com.vn
ln -s ../sites-available/mcp.dienmayelc.com.vn /etc/nginx/sites-enabled/
nginx -t && systemctl reload nginx
certbot certonly --webroot -w /var/www/certbot -d mcp.dienmayelc.com.vn --deploy-hook 'systemctl reload nginx'
cp deploy/nginx/mcp.dienmayelc.com.vn /etc/nginx/sites-available/
nginx -t && systemctl reload nginx
```

Kiểm: `https://dienmayelc.com.vn/` trả 200, `https://mcp.dienmayelc.com.vn/brands` trả 404.

## Lùi

```sh
rm /etc/nginx/sites-enabled/mcp.dienmayelc.com.vn && nginx -t && systemctl reload nginx
```

Tắt riêng MCP mà giữ nginx: đặt biến repo `MCP_ENABLED=false` rồi chạy lại Deploy.

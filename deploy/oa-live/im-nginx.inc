location ~ ^/v1/im/conversations/[1-9][0-9]*/files$ {
    proxy_pass http://127.0.0.1:18195;
    proxy_http_version 1.1;
    proxy_set_header Host $host;
    proxy_set_header X-Forwarded-Proto https;
    proxy_set_header Cookie "";
    proxy_set_header Authorization $yb_oa_upstream_authorization;
    proxy_hide_header Set-Cookie;
    if ($yb_oa_block_explicit_auth) { return 409; }
    if ($yb_oa_foreign_mutation) { return 403; }
    client_max_body_size 302m;
    proxy_request_buffering off;
    proxy_read_timeout 8m;
    proxy_send_timeout 8m;
}
location /v1/im/ {
    proxy_pass http://127.0.0.1:18195;
    proxy_http_version 1.1;
    proxy_set_header Host $host;
    proxy_set_header X-Forwarded-Proto https;
    proxy_set_header Cookie "";
    proxy_set_header Authorization $yb_oa_upstream_authorization;
    proxy_hide_header Set-Cookie;
    if ($yb_oa_block_explicit_auth) { return 409; }
    if ($yb_oa_foreign_mutation) { return 403; }
    client_max_body_size 20k;
    proxy_read_timeout 8m;
    proxy_send_timeout 8m;
}
location = /ws/im {
    proxy_pass http://127.0.0.1:18196/connection/websocket;
    proxy_http_version 1.1;
    proxy_set_header Upgrade $http_upgrade;
    proxy_set_header Connection "upgrade";
    proxy_set_header Host $host;
    proxy_set_header Cookie "";
    proxy_set_header Authorization "";
    proxy_read_timeout 75s;
    access_log off;
}


location = /oa-api/orders/order-lines {
    proxy_pass http://127.0.0.1:18195;
    proxy_http_version 1.1;
    proxy_set_header Host $host;
    proxy_set_header X-Forwarded-Proto https;
    proxy_set_header Cookie "";
    proxy_set_header Authorization $yb_oa_upstream_authorization;
    if ($yb_oa_block_explicit_auth) { return 409; }
}
location ~ ^/v1/(?:tasks/[1-9][0-9]*/(?:submit-design|audit/decision)|assets/upload-sessions(?:/[A-Za-z0-9_-]+/(?:complete|cancel))?)$ {
    proxy_pass http://127.0.0.1:18198;
    proxy_http_version 1.1;
    proxy_set_header Host $host;
    proxy_set_header X-Forwarded-Proto https;
    proxy_set_header Cookie "";
    proxy_set_header Authorization $yb_oa_upstream_authorization;
    proxy_hide_header Set-Cookie;
    if ($yb_oa_block_explicit_auth) { return 409; }
    if ($yb_oa_foreign_mutation) { return 403; }
}

FROM nginx:1.25

RUN apt-get update && apt-get install -y --no-install-recommends \
    git build-essential cmake libpcre3-dev libpcre2-dev libssl-dev libxml2 libxml2-dev \
    libyajl-dev pkgconf zlib1g-dev wget ca-certificates perl \
    autoconf automake libtool pkg-config libcurl4-openssl-dev \
 && rm -rf /var/lib/apt/lists/*

WORKDIR /tmp

RUN git clone --depth 1 -b v3/master https://github.com/SpiderLabs/ModSecurity.git libmodsecurity \
 && cd libmodsecurity \
 && git submodule init && git submodule update \
 && ./build.sh \
 && ./configure \
 && make -j"$(nproc)" \
 && make install

RUN git clone --depth 1 https://github.com/SpiderLabs/ModSecurity-nginx.git /tmp/ModSecurity-nginx


RUN NGINX_VER=$(nginx -v 2>&1 | awk -F/ '{print $2}') \
 && apt-get update && apt-get install -y --no-install-recommends ca-certificates wget gnupg dirmngr \
 && mkdir -p /tmp/nginx-src && cd /tmp/nginx-src \
 && wget http://nginx.org/download/nginx-${NGINX_VER}.tar.gz \
 && tar zxvf nginx-${NGINX_VER}.tar.gz \
 && cd nginx-${NGINX_VER} \
 && ./configure --with-compat --add-dynamic-module=/tmp/ModSecurity-nginx \
 && make modules

RUN NGINX_VER=$(nginx -v 2>&1 | awk -F/ '{print $2}') \
 && cp /tmp/nginx-src/nginx-${NGINX_VER}/objs/ngx_http_modsecurity_module.so /etc/nginx/modules/


COPY nginx.conf /etc/nginx/nginx.conf
COPY default.conf /etc/nginx/conf.d/default.conf
COPY modsecurity.conf /etc/nginx/modsecurity.conf
COPY rules /etc/nginx/modsec_rules

RUN mkdir -p /var/log/modsecurity && chown -R www-data:www-data /var/log/modsecurity

EXPOSE 80

CMD ["nginx", "-g", "daemon off;"]

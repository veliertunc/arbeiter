# Build from the repository root: docker build -f apps/docs/Dockerfile .
FROM node:24-alpine AS build
WORKDIR /src
ENV ASTRO_TELEMETRY_DISABLED=1
COPY package.json ./
COPY sdk/js/package.json sdk/js/
COPY apps/docs/package.json apps/docs/
RUN npm install --no-audit --no-fund --workspace @arbeiter/docs --workspace @arbeiter/auth-sdk
COPY sdk/js sdk/js
COPY apps/docs apps/docs
RUN npm run build --workspace @arbeiter/docs

FROM nginxinc/nginx-unprivileged:stable-alpine
COPY docker/nginx-static.conf /etc/nginx/conf.d/default.conf
COPY --from=build /src/apps/docs/dist /usr/share/nginx/html
EXPOSE 8080

# Build from the repository root: docker build -f apps/blog/Dockerfile .
FROM node:24-alpine AS build
WORKDIR /src
ENV ASTRO_TELEMETRY_DISABLED=1
COPY package.json ./
COPY apps/blog/package.json apps/blog/
RUN npm install --no-audit --no-fund --workspace @arbeiter/blog
COPY apps/blog apps/blog
RUN npm run build --workspace @arbeiter/blog

FROM nginxinc/nginx-unprivileged:stable-alpine
COPY docker/nginx-static.conf /etc/nginx/conf.d/default.conf
COPY --from=build /src/apps/blog/dist /usr/share/nginx/html
EXPOSE 8080

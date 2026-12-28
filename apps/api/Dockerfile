# Build from the repository root: docker build -f apps/api/Dockerfile .
FROM node:24-alpine AS manifests
WORKDIR /src
COPY package.json ./
COPY sdk/js/package.json sdk/js/
COPY apps/api/package.json apps/api/

FROM manifests AS build
RUN npm install --no-audit --no-fund --workspace @arbeiter/api-console --workspace @arbeiter/auth-sdk
COPY sdk/js sdk/js
COPY apps/api apps/api
RUN npm run build --workspace @arbeiter/api-console

FROM manifests
ENV NODE_ENV=production PORT=4000
RUN npm install --omit=dev --no-audit --no-fund --workspace @arbeiter/api-console --workspace @arbeiter/auth-sdk
COPY sdk/js sdk/js
COPY apps/api/server apps/api/server
COPY --from=build /src/apps/api/dist apps/api/dist
WORKDIR /src/apps/api
EXPOSE 4000
USER node
CMD ["node", "--import", "tsx", "server/index.ts"]

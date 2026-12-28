# Build from the repository root: docker build -f apps/web/Dockerfile .
FROM node:24-alpine AS build
WORKDIR /src
ENV NEXT_TELEMETRY_DISABLED=1
COPY package.json ./
COPY sdk/js/package.json sdk/js/
COPY apps/web/package.json apps/web/
RUN npm install --no-audit --no-fund --workspace @arbeiter/web --workspace @arbeiter/auth-sdk
COPY sdk/js sdk/js
COPY apps/web apps/web
# Next.js inlines this into the browser bundle, so changing it requires a rebuild.
ARG NEXT_PUBLIC_AUTH_API_URL=http://localhost:8080
ENV NEXT_PUBLIC_AUTH_API_URL=$NEXT_PUBLIC_AUTH_API_URL
RUN NEXT_OUTPUT=standalone npm run build --workspace @arbeiter/web

FROM node:24-alpine
WORKDIR /app
ENV NODE_ENV=production NEXT_TELEMETRY_DISABLED=1 HOSTNAME=0.0.0.0 PORT=3000
COPY --from=build /src/apps/web/.next/standalone ./
COPY --from=build /src/apps/web/.next/static ./apps/web/.next/static
EXPOSE 3000
USER node
CMD ["node", "apps/web/server.js"]

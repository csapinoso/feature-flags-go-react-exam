# Frontend Dockerfile — build React app and serve with nginx
# TODO: Pass VITE_API_BASE at build time (e.g. http://backend:8080) so the app calls the backend in Docker
FROM node:20-alpine AS build
WORKDIR /app
COPY package.json package-lock.json* ./
RUN npm ci || npm i
COPY . .

ENV VITE_API_BASE=${VITE_API_BASE}
RUN npm run build

FROM nginx:alpine
COPY --from=build /app/dist /usr/share/nginx/html
EXPOSE 80
CMD ["nginx", "-g", "daemon off;"]

# Base stage
FROM node:20-alpine AS base
WORKDIR /app
# Install dependencies
COPY package.json package-lock.json ./
RUN npm install

# Development stage
FROM base AS dev
# Copy source code (optional if mounting volume)
COPY . .
# Start Expo Web
# --tunnel might be needed depending on network, but starting simple
CMD ["npx", "expo", "start", "--web"]

# Builder stage for Production
FROM base AS builder
COPY . .
# Build for web
RUN npx expo export -p web

# Production Runtime stage
FROM nginx:alpine AS prod
# Copy built assets to Nginx html directory
COPY --from=builder /app/dist /usr/share/nginx/html
# Expose port
EXPOSE 80
# Start Nginx
CMD ["nginx", "-g", "daemon off;"]

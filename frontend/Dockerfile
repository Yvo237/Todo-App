# Étape 1 : build avec Node
FROM node:18 AS build
WORKDIR /app
COPY package*.json ./
RUN npm install
COPY . .
RUN npm run build

# Étape 2 : serveur Nginx
FROM nginx:alpine

# Copie la configuration Nginx
COPY nginx.conf /etc/nginx/nginx.conf

# Copie le build React dans le dossier Nginx
COPY --from=build /app/dist /usr/share/nginx/html

EXPOSE 80
CMD ["nginx", "-g", "daemon off;"]
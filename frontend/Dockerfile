FROM node:22-alpine
WORKDIR /app

# install dependencies
COPY package*.json ./
RUN npm install

COPY . .

EXPOSE 5173

# running in dev mode for now
CMD ["npm", "run", "dev", "--", "--host", "0.0.0.0"]
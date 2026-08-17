# Build
- `docker build -t restapi-template .`

# Run
- `docker run -d --name restapi-template -p 8080:8080 restapi-template`

# Logs / stop / remove
- `docker logs -f restapi-template`
- `docker stop restapi-template`
- `docker rm restapi-template`
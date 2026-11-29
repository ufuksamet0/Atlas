FROM python:3.12-alpine
WORKDIR /srv
COPY index.html index.html
EXPOSE 8000
CMD ["python3", "-m", "http.server", "8000", "--directory", "/srv"]

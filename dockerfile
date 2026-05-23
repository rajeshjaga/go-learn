FROM golang:tip-bookworm@sha256:87025993bd4d93adda623b1b077d99812f7425f8c48f8a55272ef3d6b3a6d4f3

WORKDIR /app

COPY . .

EXPOSE 3333

CMD ["go", "run", "main.go"]

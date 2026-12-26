# Where the programs are made and checked.
#   docker build -t lcp-expenses . && docker run --rm --network none lcp-expenses
FROM golang:1.25-alpine
RUN apk add --no-cache git && git config --system --add safe.directory '*'
RUN go build std
WORKDIR /work
COPY . /example
CMD ["sh", "/example/check.sh"]

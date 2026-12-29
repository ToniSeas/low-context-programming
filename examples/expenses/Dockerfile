# Where the programs are made and checked.
#   docker build -t lcp-expenses . && docker run --rm --network none lcp-expenses
FROM golang:1.25-alpine@sha256:1ae0735f00daffa3aaf1363a5184c0d2dc55c78e3db4ec70241cdac97bf84b59
RUN apk add --no-cache git && git config --system --add safe.directory '*'
# The cache is outside the home folder, because a session isn't root in here.
ENV GOCACHE=/cache
RUN go build std && chmod -R a+rwX /cache
WORKDIR /work
COPY . /example
CMD ["sh", "/example/check.sh"]

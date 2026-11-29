FROM golang:1.26-bookworm
RUN apt-get update && apt-get install -y gnucobol && rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY . .
RUN cobc -x -free -o transaksi cobol/transaksi.cob && go build -o server . && mkdir -p data
CMD ["sh", "-c", "[ -f data/konser.dat ] || ./transaksi INIT; ./server"]

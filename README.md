# Commands

# Use vscode

# Fix vscode permission denied

# sudo chown -R $(whoami):vscode /go/pkg/

# Systemctl

# ./grafana-agent-linux-amd64 --config.file=agent-config.yaml

# curl -O -L "https://github.com/grafana/agent/releases/latest/download/grafana-agent-linux-amd64.zip"   

# \&\& unzip "grafana-agent-linux-amd64.zip"   

# \&\& chmod a+x grafana-agent-linux-amd64

# api token name

# crm-back-dev

# curl localhost:8080/metrics

# cat << EOF > /home/tim/agent-config.yaml

# metrics:

# &nbsp; global:

# &nbsp;   scrape\_interval: 30s

# &nbsp; configs:

# &nbsp;   name: hosted-prometheus

# &nbsp;   scrape\_configs:

# &nbsp;     job\_name: crm-back-dev

# &nbsp;     static\_configs:

# &nbsp;       targets: \['localhost:8080']

# &nbsp;   remote\_write:

# &nbsp;     url: https://prometheus-prod-24-prod-eu-west-2.grafana.net/api/prom/push

# &nbsp;     basic\_auth:

# &nbsp;       username: <YOUR\_GRAFANA\_USER>

# &nbsp;       password: <YOUR\_GRAFANA\_TOKEN>

# traces:

# &nbsp; configs:

# &nbsp;   name: default

# &nbsp;   remote\_write:

# &nbsp;     endpoint: tempo-prod-10-prod-eu-west-2.grafana.net:443

# &nbsp;     basic\_auth:

# &nbsp;       username: <YOUR\_GRAFANA\_USER>

# &nbsp;       password: <YOUR\_GRAFANA\_TOKEN>

# receivers:

# &nbsp; jaeger:

# &nbsp;   protocols:

# &nbsp;     thrift\_binary:

# &nbsp;     thrift\_compact:

# &nbsp;     thrift\_http:

# &nbsp; zipkin:

# &nbsp; otlp:

# &nbsp;   protocols:

# &nbsp;     http:

# &nbsp;     grpc:

# &nbsp;     opencensus:

# EOF

# 

# sudo cat << EOF > /etc/systemd/system/grafana-agent.service

# \[Unit]

# Description=grafana-agent

# \[Service]

# ExecStart=/home/tim/grafana-agent-linux-amd64 --config.file=/home/tim/agent-config.yaml

# Restart=always

# \[Install]

# WantedBy=multi-user.target

# EOF

# systemctl enable grafana-agent.service

# systemctl start grafana-agent.service

# 

# Fluent-Bit

# sudo nano /etc/fluent-bit/parsers.conf

# \[PARSER]

# Name         docker2

# Format       json

# Time\_Keep    off

# 

# sudo nano /etc/fluent-bit/fluent-bit.conf

# 

# \[INPUT]

# Name     tail

# Path     /var/lib/docker/containers//.log

# Parser   docker

# Tag      docker.\*

# \[FILTER]

# name          parser

# Match         \*

# Parser        docker2

# key\_name      log

# Reserve\_Data  On

# Preserve\_Key  On

# \[OUTPUT]

# Name         loki

# Match        \*

# Host         logs-prod-012.grafana.net

# port         443

# line\_format  json

# HTTP\_User    <YOUR\_LOKI\_USER>

# HTTP\_Passwd  <YOUR\_LOKI\_TOKEN>

# Labels       job=fluentbit

# tls         on

# tls.verify  on

# 

# Cli

# git clone https://github.com/grafana/loki.git

# cd loki

# make logcli

# cp cmd/logcli/logcli /usr/local/bin/logcli

# 

# export LOKI\_ADDR=https://logs-prod-012.grafana.net

# export LOKI\_USERNAME=<YOUR\_LOKI\_USER>

# export LOKI\_PASSWORD=<YOUR\_LOKI\_TOKEN>

# 

# eval "$(logcli --completion-script-bash)"

# eval "$(logcli --completion-script-zsh)"

# logcli --addr=$LOKI\_ADDR --username=$LOKI\_USERNAME --password=$LOKI\_PASSWORD query '{job="fluentbit"}'

# 

# DB

# Max parallel workers per gather = 0

# SELECT cron.schedule('\* \* \* \* \*' , 'VACUUM');

# SELECT cron.schedule('30 \* \* \* \*' , 'VACUUM ANALYZE');

# SELECT cron.schedule('30 3 \* \* \*' , 'VACUUM FULL');

# SELECT \* from cron.job;

# SELECT \* from cron.job\_run\_details;

# 

# Atlas

# atlas schema inspect -u "postgres://default:<YOUR\_DB\_PASSWORD>@postgres:5432/main?sslmode=disable" --format '{{ sql . }}' > schema.sql

# atlas schema inspect -u "postgres://default:<YOUR\_DB\_PASSWORD>@postgres:5432/main?sslmode=disable" > schema.hcl

# 

# atlas schema apply \\

# -u "postgres://default:<YOUR\_DB\_PASSWORD>@postgres:5432/main?sslmode=disable" \\

# --dev-url "postgres://default:<YOUR\_DB\_PASSWORD>@postgres:5432/temp?sslmode=disable" \\

# --to file://schema.sql

# atlas schema inspect \\

# -u "postgres://default:<YOUR\_DB\_PASSWORD>@postgres:5432/main?sslmode=disable" \\

# --web

# atlas migrate diff initial \\

# --dir "file://migrations2" \\

# --to "file://schema.sql" \\

# --format '{{ sql . }}' \\

# --dev-url "postgres://default:<YOUR\_DB\_PASSWORD>@postgres:5432/temp?sslmode=disable"

# 

# atlas migrate diff initial \\

# --dir "file://migrations2" \\

# --to "file://schema.sql" \\

# --format '{{ sql . }}' \\

# --dev-url "postgres://default:<YOUR\_DB\_PASSWORD>@postgres:5432/temp?sslmode=disable"

# 

# atlas schema apply \\

# -u "postgres://default:<YOUR\_DB\_PASSWORD>@postgres:5432/main?sslmode=disable" \\

# --dev-url "postgres://default:<YOUR\_DB\_PASSWORD>@postgres:5432/temp?sslmode=disable" \\

# --to "file://migrations2"


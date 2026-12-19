FROM debian:12

COPY bin/webhook-service-linux /usr/local/bin/webhook-service

ENTRYPOINT ["/usr/local/bin/webhook-service", "run", "-config", "/etc/webhook/config.yaml", "--debug"]

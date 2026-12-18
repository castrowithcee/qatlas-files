# SSH hosts of the scenario, one target per distribution. Passwords, login keys and host keys are made for each run.
# Only Debian has rg, so that a search of text takes every way.

FROM ubuntu:24.04@sha256:168a88cc61bdd95c8f871e3903d4e0a525e340c2b28a70dadd6d1503ecc7c391 AS ubuntu
RUN apt-get update \
	&& DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends openssh-server sudo git curl trash-cli zip unzip zstd \
	&& rm -rf /var/lib/apt/lists/* /etc/ssh/ssh_host_*
COPY setup.sh start.sh /e2e/
RUN sh /e2e/setup.sh
CMD ["sh", "/e2e/start.sh"]

FROM debian:13@sha256:3cda3ca472ce45507a5109c6a3907093e24d9ae67d55954c9a07a45665dafba2 AS debian
RUN apt-get update \
	&& DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends openssh-server sudo git curl trash-cli ripgrep zip unzip zstd \
	&& rm -rf /var/lib/apt/lists/* /etc/ssh/ssh_host_*
COPY setup.sh start.sh /e2e/
RUN sh /e2e/setup.sh
CMD ["sh", "/e2e/start.sh"]

FROM rockylinux/rockylinux:9@sha256:bb5755f96bec05ff26165e779ec843d7167544be9e50770508f307019a6d05c4 AS rocky
RUN dnf install -y openssh-server openssh-clients sudo git tar gzip zip unzip zstd && dnf clean all && rm -f /etc/ssh/ssh_host_*
COPY setup.sh start.sh /e2e/
RUN sh /e2e/setup.sh
CMD ["sh", "/e2e/start.sh"]

# Firmware OTA container

The image builds the deterministic firmware OTA control plane. The application
is an infrastructure component and keeps all state in process memory for
reproducible tests; production deployments can replace the checkpoint and
artifact adapters.

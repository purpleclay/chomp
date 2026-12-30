# Pinned by digest, which also pins the Go toolchain it ships
FROM gcr.io/oss-fuzz-base/base-builder-go@sha256:2ceac8f1306d2da48ef38ac0bd0df8c30119bd5aa2299682e178f3a9ca85af4a
COPY . $SRC/chomp
WORKDIR $SRC/chomp
COPY .clusterfuzzlite/build.sh $SRC/

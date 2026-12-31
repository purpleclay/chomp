# Pinned by digest, which also pins the Go toolchain it ships
FROM gcr.io/oss-fuzz-base/base-builder-go@sha256:160198a379a19e970abe36aeb40e3311ef81377c134398a8cc93aef17d72c91b
COPY . $SRC/chomp
WORKDIR $SRC/chomp
COPY .clusterfuzzlite/build.sh $SRC/

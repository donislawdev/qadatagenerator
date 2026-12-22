# The scanner semgrep.yml runs, by the bytes of its image and not only by its
# version, because a tag can be pushed again.
#
# It is a Dockerfile of one line so that Dependabot reads it. A version written
# inside a workflow step is watched by nothing.
#
# The image of the makers rather than a list of Python packages. Measured on
# 2026-12-15 in a neighbouring project of the same owner: installed by pip the
# scanner is 66 packages to pin, two of which carry known vulnerabilities its
# own version requirements do not let anybody raise. The image runs in one job
# that reads the tree, holds no secret and lives for one scan.
#
# LGPL-2.1, read on 2026-12-22 in its repository. It reads the tree and is
# never part of anything this project ships.
FROM semgrep/semgrep:1.189.0@sha256:2408c330d17e5454690bb878ecbe48161ca20dca131c763128f0dc4b01e27d40

# Sourced (hidden) by demo.tape. Builds a throwaway git repo from the kestra
# corpus files, with a feature branch that breaks two of its written rules:
# a non-conventional commit title and an empty Description section. The
# Frontend Checklist is left out, as the template says to when there are no
# frontend changes.
export PATH="/src/dist/demo:$PATH"
export GIT_AUTHOR_NAME=demo GIT_AUTHOR_EMAIL=demo@example.com
export GIT_COMMITTER_NAME=demo GIT_COMMITTER_EMAIL=demo@example.com
rm -rf /tmp/upstream /tmp/kestra
mkdir -p /tmp/upstream && cp -r /src/testdata/corpus/kestra/repo/. /tmp/upstream/
git -C /tmp/upstream init -q -b develop && git -C /tmp/upstream add -A && git -C /tmp/upstream commit -q -m init
git clone -q /tmp/upstream /tmp/kestra
cd /tmp/kestra || return
git checkout -q -b retry-option
mkdir -p core/src/main/java && echo "class Retry {}" > core/src/main/java/Retry.java
git add -A && git commit -q -m "Added a retry option to the HTTP task"
cat > pr.md <<'EOF'
### 🔗 Related Issue

Closes #1234

### ✨ Description

<!-- What does this PR change, from the user's point of view? Example: Replaces legacy scroll directive with the new API. -->

### 🛠️ Backend Checklist

- [x] Code compiles and tests pass for the touched modules (`./gradlew :core:test`)
- [x] New behavior is covered by unit or integration tests

### 📝 Additional Notes

Retries use the existing backoff settings.

### 🤖 AI Authors

Written with help from an AI coding agent. I read and tested the change myself.
EOF
PS1='$ '

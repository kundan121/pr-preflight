# Sourced (hidden) by demo.tape. Builds a throwaway git repo from the kestra
# corpus files, with a feature branch that breaks two of its written rules:
# a non-conventional commit title and an unfilled PR template section.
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

Adds a retry option to the HTTP task.

### 🎨 Frontend Checklist

No frontend changes.

### 🛠️ Backend Checklist

### 📝 Additional Notes

### 🤖 AI Authors

Written with help from an AI coding agent. I read and tested the change myself.
EOF
PS1='$ '

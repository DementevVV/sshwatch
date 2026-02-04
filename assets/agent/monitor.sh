#!/bin/bash
# SSH Monitoring Agent - PAM Hook Script
# Sends SSH login/logout notifications to Telegram

set -euo pipefail

# Configuration
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
CONFIG_FILE="$SCRIPT_DIR/config.conf"
LOG_FILE="${LOG_FILE:-/var/log/ssh-monitor.log}"
MAX_RETRIES=3
RETRY_DELAY=2

# Function to log messages
log_message() {
    local level="$1"
    shift
    local message="$*"
    local timestamp
    timestamp="$(date -u '+%Y-%m-%d %H:%M:%S UTC')"
    
    # Log to file if writable, otherwise skip silently
    if [[ -w "$LOG_FILE" ]] || [[ -w "$(dirname "$LOG_FILE")" ]]; then
        echo "[${timestamp}] [${level}] ${message}" >> "$LOG_FILE" 2>/dev/null || true
    fi
}

# Load configuration
if [[ -f "$CONFIG_FILE" ]]; then
  # shellcheck disable=SC1090
  source "$CONFIG_FILE"
else
  log_message "WARN" "Config file not found: $CONFIG_FILE"
fi

TELEGRAM_BOT_TOKEN="${TELEGRAM_BOT_TOKEN:-}"
TELEGRAM_CHAT_ID="${TELEGRAM_CHAT_ID:-}"
SERVER_NAME="${SERVER_NAME:-$(hostname)}"

PAM_USER_VAL="${PAM_USER:-unknown}"
PAM_RHOST_VAL="${PAM_RHOST:-unknown}"
PAM_TYPE_VAL="${PAM_TYPE:-unknown}"
HOSTNAME_VAL="$(hostname)"
TS_UTC="$(date -u '+%Y-%m-%d %H:%M:%S UTC')"

# Validate configuration
if [[ -z "$TELEGRAM_BOT_TOKEN" || -z "$TELEGRAM_CHAT_ID" ]]; then
  log_message "WARN" "Telegram credentials not configured, skipping notification"
  exit 0
fi

# Determine event type and format message accordingly
case "$PAM_TYPE_VAL" in
  open_session)
    EMOJI="🔓"
    EVENT_TYPE="Login"
    STATUS_EMOJI="✅"
    STATUS_TEXT="Connected"
    ;;
  close_session)
    EMOJI="🔒"
    EVENT_TYPE="Logout"
    STATUS_EMOJI="👋"
    STATUS_TEXT="Disconnected"
    ;;
  *)
    EMOJI="🔐"
    EVENT_TYPE="Session"
    STATUS_EMOJI="ℹ️"
    STATUS_TEXT="$PAM_TYPE_VAL"
    ;;
esac

MESSAGE="${EMOJI} SSH ${EVENT_TYPE}

Server: ${SERVER_NAME}
User: ${PAM_USER_VAL}
Source IP: ${PAM_RHOST_VAL}
Time: ${TS_UTC}
Hostname: ${HOSTNAME_VAL}

Status: ${STATUS_EMOJI} ${STATUS_TEXT}"

# Function to send Telegram message with retry logic
send_telegram() {
    local attempt=1
    local http_code
    local response
    
    while [[ $attempt -le $MAX_RETRIES ]]; do
        response=$(curl -sS -w "\n%{http_code}" -X POST \
            "https://api.telegram.org/bot${TELEGRAM_BOT_TOKEN}/sendMessage" \
            -d "chat_id=${TELEGRAM_CHAT_ID}" \
            --data-urlencode "text=${MESSAGE}" \
            -d "disable_web_page_preview=true" \
            --max-time 10 \
            2>&1) || true
        
        http_code=$(echo "$response" | tail -n 1)
        
        if [[ "$http_code" == "200" ]]; then
            log_message "INFO" "Notification sent successfully (${EVENT_TYPE}: ${PAM_USER_VAL}@${PAM_RHOST_VAL})"
            return 0
        fi
        
        log_message "WARN" "Failed to send notification (attempt $attempt/$MAX_RETRIES, HTTP $http_code)"
        
        if [[ $attempt -lt $MAX_RETRIES ]]; then
            sleep $RETRY_DELAY
        fi
        
        ((attempt++))
    done
    
    log_message "ERROR" "Failed to send notification after $MAX_RETRIES attempts"
    return 1
}

# Send notification
send_telegram

exit 0

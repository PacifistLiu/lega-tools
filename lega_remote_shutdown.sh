#!/bin/bash

LOGFILE="/tmp/legamaster_online.log"
LOGFILE2="/tmp/legamaster_shutdown.log"
TO="emanuel.herrmann@uni-ulm.de"
FROM="noreply@uni-ulm.de"
SUBJECT="[MDM-PROD] Legamaster Cronjob"

lega-devs -t > "$LOGFILE" 2>&1

if [[ -s "$LOGFILE" ]]; then
cat "$LOGFILE" | mail -s "$SUBJECT" -r "$FROM" "$TO"
fi

# uncomment the following lines before implementing cronjob
# lega-devs | lega-shutdown > "$LOGFILE2" 2>&1

if [[ -s "$LOGFILE2" ]]; then
cat "$LOGFILE2" | mail -s "$SUBJECT" -r "$FROM" "$TO"
fi

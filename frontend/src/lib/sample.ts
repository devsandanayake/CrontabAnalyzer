export const SAMPLE_CRONTAB = `SHELL=/bin/bash
MAILTO=ops@example.com

# Nightly database backup
0 2 * * * /usr/local/bin/backup.sh --full >> /var/log/backup.log 2>&1

# Sales report email
0 2 * * 1-5 /opt/reports/daily_sales.py

# Clear old uploads
30 3 * * 0 rm -rf $UPLOAD_DIR/tmp/*

# Health check
*/5 * * * * curl -fsS https://example.com/health > /dev/null

# Archive logs on the 1st and every Monday
0 4 1 * 1 tar czf /backups/logs-$(date +%F).tgz /var/log/app

# Sync to S3
0 */6 * * * aws s3 sync /data s3://company-backups --delete

@reboot /opt/app/start.sh
`;

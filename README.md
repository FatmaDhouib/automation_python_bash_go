# Automation Scripts - DevOps TP

This repository contains 10 automation exercises implemented in **Python**, **Shell (Bash)**, and **Go**. Each script performs common system administration and DevOps tasks.

## 📋 Table of Contents

1. [Requirements](#requirements)
2. [Installation](#installation)
3. [Project Structure](#project-structure)
4. [Exercises Overview](#exercises-overview)
5. [Usage Instructions](#usage-instructions)
6. [Testing](#testing)
7. [Platform Compatibility](#platform-compatibility)

---

## 🔧 Requirements

### Python Scripts
- **Python 3.6+**
- Standard library only (no external dependencies)

### Shell Scripts
- **Bash 4.0+**
- Common Unix utilities: `find`, `zip`, `curl`, `df`, `ps`, `who`
- For service management: `systemctl` or `service`
- For email: `mail` or `sendmail` (optional)
- For cron: `crontab`

### Go Scripts
- **Go 1.16+**
- Standard library only (no external dependencies)

---

## 📦 Installation

### 1. Clone or Download
```bash
cd ~/Desktop/Automation
```

### 2. Make Shell Scripts Executable
```bash
chmod +x shell/*.sh
```

### 3. Verify Python Installation
```bash
python3 --version
```

### 4. Verify Go Installation
```bash
go version
```

---

## 📁 Project Structure

```
Automation/
├── python/
│   ├── 01_clean_logs.py
│   ├── 02_backup_zip.py
│   ├── 03_check_website.py
│   ├── 04_disk_monitor.py
│   ├── 05_restart_service.py
│   ├── 06_list_users.py
│   ├── 07_send_email.py
│   ├── 08_largest_files.py
│   ├── 09_schedule_cron.py
│   └── 10_count_processes.py
├── shell/
│   ├── 01_clean_logs.sh
│   ├── 02_backup_zip.sh
│   ├── 03_check_website.sh
│   ├── 04_disk_monitor.sh
│   ├── 05_restart_service.sh
│   ├── 06_list_users.sh
│   ├── 07_send_email.sh
│   ├── 08_largest_files.sh
│   ├── 09_schedule_cron.sh
│   └── 10_count_processes.sh
├── go/
│   ├── 01_clean_logs.go
│   ├── 02_backup_zip.go
│   ├── 03_check_website.go
│   ├── 04_disk_monitor.go
│   ├── 05_restart_service.go
│   ├── 06_list_users.go
│   ├── 07_send_email.go
│   ├── 08_largest_files.go
│   ├── 09_schedule_cron.go
│   └── 10_count_processes.go
└── README.md
```

---

## 📚 Exercises Overview

| # | Exercise | Description |
|---|----------|-------------|
| 01 | Clean Logs | Remove log files older than 7 days |
| 02 | Backup to ZIP | Create compressed archive of a directory |
| 03 | Check Website | Verify website availability (HTTP 200) |
| 04 | Disk Monitor | Alert when disk space falls below threshold |
| 05 | Restart Service | Restart a system service (e.g., nginx) |
| 06 | List Users | Display currently logged-in users |
| 07 | Send Email | Send email alert with custom message |
| 08 | Largest Files | Find and display the 5 largest files |
| 09 | Schedule Cron | Add a cron job for daily execution |
| 10 | Count Processes | Count processes for a specific user |

---

## 🚀 Usage Instructions

### Exercise 01: Clean Logs

**Remove log files older than 7 days**

```bash
# Python
python3 python/01_clean_logs.py /var/log/myapp

# Shell
./shell/01_clean_logs.sh /var/log/myapp

# Go
go run go/01_clean_logs.go /var/log/myapp
```

### Exercise 02: Backup to ZIP

**Create a ZIP backup of a directory**

```bash
# Python
python3 python/02_backup_zip.py /etc /tmp/backup.zip

# Shell
./shell/02_backup_zip.sh /etc /tmp/backup.zip

# Go
go run go/02_backup_zip.go /etc /tmp/backup.zip
```

### Exercise 03: Check Website

**Check if a website is accessible**

```bash
# Python
python3 python/03_check_website.py https://example.com

# Shell
./shell/03_check_website.sh https://example.com

# Go
go run go/03_check_website.go https://example.com
```

### Exercise 04: Disk Monitor

**Monitor disk space and alert if below threshold**

```bash
# Python (path, threshold%)
python3 python/04_disk_monitor.py / 10

# Shell
./shell/04_disk_monitor.sh / 10

# Go
go run go/04_disk_monitor.go / 10
```

### Exercise 05: Restart Service

**Restart a system service (requires sudo)**

```bash
# Python
sudo python3 python/05_restart_service.py nginx

# Shell
./shell/05_restart_service.sh nginx

# Go
sudo go run go/05_restart_service.go nginx
```

### Exercise 06: List Users

**List currently logged-in users**

```bash
# Python
python3 python/06_list_users.py

# Shell
./shell/06_list_users.sh

# Go
go run go/06_list_users.go
```

### Exercise 07: Send Email

**Send an email alert**

```bash
# Python - Configure SMTP settings first
export SMTP_SERVER="smtp.gmail.com"
export SMTP_PORT="587"
export FROM_EMAIL="your-email@gmail.com"
export EMAIL_PASSWORD="your-app-password"

python3 python/07_send_email.py recipient@example.com "Subject" "Message"

# Shell (requires mailutils)
./shell/07_send_email.sh recipient@example.com "Subject" "Message"

# Go
go run go/07_send_email.go recipient@example.com "Subject" "Message"
```

**Email Setup Notes:**
- For Gmail, create an [App Password](https://support.google.com/accounts/answer/185833)
- Install mailutils on Linux: `sudo apt install mailutils` (Debian/Ubuntu) or `sudo yum install mailx` (RHEL/CentOS)

### Exercise 08: Largest Files

**List the 5 largest files in a directory**

```bash
# Python
python3 python/08_largest_files.py /path/to/directory 5

# Shell
./shell/08_largest_files.sh /path/to/directory 5

# Go
go run go/08_largest_files.go /path/to/directory 5
```

### Exercise 09: Schedule Cron

**Add a cron job to run daily at 2 AM**

```bash
# Python
python3 python/09_schedule_cron.py /path/to/script.sh "0 2 * * *"

# Shell
./shell/09_schedule_cron.sh /path/to/script.sh "0 2 * * *"

# Go
go run go/09_schedule_cron.go /path/to/script.sh "0 2 * * *"
```

**Cron Schedule Format:**
```
* * * * *
│ │ │ │ │
│ │ │ │ └── Day of week (0-7, 0 and 7 are Sunday)
│ │ │ └──── Month (1-12)
│ │ └────── Day of month (1-31)
│ └──────── Hour (0-23)
└────────── Minute (0-59)
```

Examples:
- `0 2 * * *` - Daily at 2 AM
- `30 14 * * 1` - Every Monday at 2:30 PM
- `0 */6 * * *` - Every 6 hours

### Exercise 10: Count Processes

**Count processes for a user**

```bash
# Python
python3 python/10_count_processes.py username

# Shell
./shell/10_count_processes.sh username

# Go
go run go/10_count_processes.go username
```

---

## 🧪 Testing

### Test Setup

Create a test directory and files:

```bash
# Create test directory with old files
mkdir -p /tmp/test_logs
touch -d "10 days ago" /tmp/test_logs/old.log
touch /tmp/test_logs/recent.log

# Create test directory for backup
mkdir -p /tmp/test_backup
echo "test" > /tmp/test_backup/file.txt
```

### Test Exercise 01 (Clean Logs)

```bash
# Python
python3 python/01_clean_logs.py /tmp/test_logs
# Should delete old.log, keep recent.log

# Shell
./shell/01_clean_logs.sh /tmp/test_logs

# Go
go run go/01_clean_logs.go /tmp/test_logs
```

### Test Exercise 02 (Backup)

```bash
# Python
python3 python/02_backup_zip.py /tmp/test_backup /tmp/test_backup.zip
ls -lh /tmp/test_backup.zip

# Shell
./shell/02_backup_zip.sh /tmp/test_backup /tmp/test_backup.zip

# Go
go run go/02_backup_zip.go /tmp/test_backup /tmp/test_backup.zip
```

### Test Exercise 03 (Website Check)

```bash
# Test with a known working site
python3 python/03_check_website.py https://www.google.com

# Test with a non-existent site
python3 python/03_check_website.py https://thiswebsitedoesnotexist123456.com
```

### Test Exercise 04 (Disk Monitor)

```bash
# Check current directory with 10% threshold
python3 python/04_disk_monitor.py . 10

# Check with very high threshold (should trigger alert)
python3 python/04_disk_monitor.py . 99
```

### Test Exercise 08 (Largest Files)

```bash
# Create test files of different sizes
mkdir -p /tmp/test_sizes
dd if=/dev/zero of=/tmp/test_sizes/large.bin bs=1M count=10
dd if=/dev/zero of=/tmp/test_sizes/medium.bin bs=1M count=5
dd if=/dev/zero of=/tmp/test_sizes/small.bin bs=1K count=100

# Test
python3 python/08_largest_files.py /tmp/test_sizes
```

### Test Exercise 10 (Count Processes)

```bash
# Count your own processes
python3 python/10_count_processes.py $USER

# On Windows
python3 python/10_count_processes.py %USERNAME%
```

---

## 💻 Platform Compatibility

| Exercise | Linux | macOS | Windows |
|----------|-------|-------|---------|
| 01 - Clean Logs | ✅ | ✅ | ⚠️* |
| 02 - Backup ZIP | ✅ | ✅ | ✅ |
| 03 - Check Website | ✅ | ✅ | ✅ |
| 04 - Disk Monitor | ✅ | ✅ | ✅ |
| 05 - Restart Service | ✅ | ✅ | ❌** |
| 06 - List Users | ✅ | ✅ | ✅ |
| 07 - Send Email | ✅ | ✅ | ⚠️*** |
| 08 - Largest Files | ✅ | ✅ | ✅ |
| 09 - Schedule Cron | ✅ | ✅ | ❌**** |
| 10 - Count Processes | ✅ | ✅ | ✅ |

**Notes:**
- \* Windows: Paths need adjustment (e.g., `C:\logs` instead of `/var/log`)
- \*\* Windows: Use `sc` command or PowerShell for service management
- \*\*\* Windows: Requires SMTP configuration, no native `mail` command
- \*\*\*\* Windows: Use Task Scheduler instead of cron

---

## 🔒 Security Notes

1. **Sudo/Root Access**: Exercises 05 and 09 require elevated privileges
2. **Email Credentials**: Never hardcode passwords; use environment variables
3. **File Permissions**: Be careful when deleting files (Exercise 01)
4. **Service Restart**: Test on non-production systems first

---

## 🐛 Troubleshooting

### Python Issues

**Problem**: `ModuleNotFoundError`
```bash
# Solution: Ensure Python 3 is installed
python3 --version
```

### Shell Issues

**Problem**: Permission denied
```bash
# Solution: Make script executable
chmod +x shell/*.sh
```

**Problem**: Command not found (curl, zip, etc.)
```bash
# Ubuntu/Debian
sudo apt install curl zip mailutils

# RHEL/CentOS
sudo yum install curl zip mailx
```

### Go Issues

**Problem**: `syscall.Statfs_t` not available on Windows
```bash
# Solution: The Go disk monitor script is designed for Unix-like systems
# Use Windows-specific alternatives or WSL
```

**Problem**: Cannot compile Go programs
```bash
# Solution: Ensure Go is installed
go version

# Install Go from https://golang.org/dl/
```

---

## 📝 Notes

- All scripts include sensible defaults and can be customized via command-line arguments
- Scripts are designed to be simple, clear, and production-ready
- Error handling is included for common failure scenarios
- Scripts work on both Linux and macOS (with noted exceptions)
- Windows compatibility varies by exercise (see compatibility table)

---

## 📖 Additional Resources

- [Python Documentation](https://docs.python.org/3/)
- [Bash Scripting Guide](https://www.gnu.org/software/bash/manual/)
- [Go Documentation](https://golang.org/doc/)
- [Cron Format](https://crontab.guru/)

---

## ✅ Quick Start

1. **Test a simple script:**
   ```bash
   python3 python/03_check_website.py https://www.google.com
   ```

2. **Run a practical task:**
   ```bash
   python3 python/08_largest_files.py ~/Downloads
   ```

3. **Set up monitoring:**
   ```bash
   python3 python/04_disk_monitor.py / 10
   ```

**Happy Automating! 🚀**

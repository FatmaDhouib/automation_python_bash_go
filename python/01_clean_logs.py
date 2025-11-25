#!/usr/bin/env python3
import os
import time
import sys

def clean_old_logs(log_dir="/var/log/myapp", days=7):
    """Remove log files older than specified days"""
    if not os.path.exists(log_dir):
        print(f"Directory {log_dir} does not exist")
        return
    
    current_time = time.time()
    cutoff_time = current_time - (days * 86400)
    deleted_count = 0
    
    for filename in os.listdir(log_dir):
        filepath = os.path.join(log_dir, filename)
        if os.path.isfile(filepath):
            file_mtime = os.path.getmtime(filepath)
            if file_mtime < cutoff_time:
                try:
                    os.remove(filepath)
                    print(f"Deleted: {filepath}")
                    deleted_count += 1
                except Exception as e:
                    print(f"Error deleting {filepath}: {e}")
    
    print(f"Total files deleted: {deleted_count}")

if __name__ == "__main__":
    log_dir = sys.argv[1] if len(sys.argv) > 1 else "/var/log/myapp"
    clean_old_logs(log_dir)

#!/usr/bin/env python3
import shutil
import sys

def check_disk_space(path="/", threshold=10):
    """Check if disk space is below threshold percentage"""
    try:
        stat = shutil.disk_usage(path)
        total = stat.total
        used = stat.used
        free = stat.free
        percent_free = (free / total) * 100
        
        print(f"Disk usage for {path}:")
        print(f"  Total: {total / (1024**3):.2f} GB")
        print(f"  Used: {used / (1024**3):.2f} GB")
        print(f"  Free: {free / (1024**3):.2f} GB ({percent_free:.2f}%)")
        
        if percent_free < threshold:
            print(f"\n⚠ ALERT: Free disk space is below {threshold}%!")
            return False
        else:
            print(f"\n✓ Disk space is adequate ({percent_free:.2f}% free)")
            return True
    except Exception as e:
        print(f"Error checking disk space: {e}")
        return False

if __name__ == "__main__":
    path = sys.argv[1] if len(sys.argv) > 1 else "/"
    threshold = int(sys.argv[2]) if len(sys.argv) > 2 else 10
    check_disk_space(path, threshold)

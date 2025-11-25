#!/usr/bin/env python3
import subprocess
import sys
import os

def add_cron_job(script_path, schedule="0 2 * * *"):
    """Add a cron job to execute a script daily at 2 AM"""
    try:
        # Verify script exists
        if not os.path.exists(script_path):
            print(f"Error: Script {script_path} does not exist")
            return False
        
        # Make script executable
        os.chmod(script_path, 0o755)
        
        # Get absolute path
        abs_path = os.path.abspath(script_path)
        
        # Create cron entry
        cron_entry = f"{schedule} {abs_path}\n"
        
        # Get existing crontab
        result = subprocess.run(["crontab", "-l"], capture_output=True, text=True)
        existing_crontab = result.stdout if result.returncode == 0 else ""
        
        # Check if entry already exists
        if abs_path in existing_crontab:
            print(f"Cron job for {abs_path} already exists")
            return True
        
        # Add new entry
        new_crontab = existing_crontab + cron_entry
        
        # Install new crontab
        process = subprocess.Popen(["crontab", "-"], stdin=subprocess.PIPE, text=True)
        process.communicate(input=new_crontab)
        
        if process.returncode == 0:
            print(f"✓ Cron job added successfully:")
            print(f"  Schedule: {schedule} (Daily at 2 AM)")
            print(f"  Script: {abs_path}")
            return True
        else:
            print("✗ Failed to add cron job")
            return False
    
    except FileNotFoundError:
        print("✗ Error: crontab command not found (not available on Windows)")
        print("On Windows, use Task Scheduler instead")
        return False
    except Exception as e:
        print(f"✗ Error: {e}")
        return False

if __name__ == "__main__":
    if len(sys.argv) < 2:
        print("Usage: python 09_schedule_cron.py <script_path> [schedule]")
        print("Default schedule: 0 2 * * * (Daily at 2 AM)")
        sys.exit(1)
    
    script_path = sys.argv[1]
    schedule = sys.argv[2] if len(sys.argv) > 2 else "0 2 * * *"
    
    add_cron_job(script_path, schedule)

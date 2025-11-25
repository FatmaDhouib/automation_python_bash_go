#!/usr/bin/env python3
import subprocess
import sys
import os

def count_user_processes(username=None):
    """Count and display number of processes for a user"""
    if username is None:
        username = os.getenv("USER") or os.getenv("USERNAME")
    
    try:
        # Use ps command on Unix-like systems
        result = subprocess.run(
            ["ps", "-u", username],
            capture_output=True,
            text=True
        )
        
        if result.returncode == 0:
            lines = result.stdout.strip().split('\n')
            # Subtract 1 for header line
            count = len(lines) - 1 if len(lines) > 1 else 0
            
            print(f"User: {username}")
            print(f"Number of processes: {count}")
            print("\nProcess list:")
            print(result.stdout)
            return count
        else:
            print(f"Error getting processes for user {username}")
            return 0
    
    except FileNotFoundError:
        # Windows alternative
        try:
            result = subprocess.run(
                ["tasklist", "/FI", f"USERNAME eq {username}"],
                capture_output=True,
                text=True,
                shell=True
            )
            
            if result.returncode == 0:
                lines = [l for l in result.stdout.strip().split('\n') if l.strip()]
                count = len(lines) - 3 if len(lines) > 3 else 0  # Skip header lines
                
                print(f"User: {username}")
                print(f"Number of processes: {count}")
                print("\nProcess list:")
                print(result.stdout)
                return count
            else:
                print(f"Error getting processes for user {username}")
                return 0
        except Exception as e:
            print(f"Error: {e}")
            return 0

if __name__ == "__main__":
    username = sys.argv[1] if len(sys.argv) > 1 else None
    count_user_processes(username)

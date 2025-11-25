#!/usr/bin/env python3
import subprocess
import platform

def list_logged_users():
    """List currently logged-in users"""
    try:
        system = platform.system()
        
        if system == "Linux" or system == "Darwin":
            result = subprocess.run(["who"], capture_output=True, text=True)
            if result.returncode == 0:
                print("Currently logged-in users:")
                print(result.stdout)
                
                # Count unique users
                users = set(line.split()[0] for line in result.stdout.strip().split('\n') if line)
                print(f"\nTotal users: {len(users)}")
            else:
                print("Error getting user list")
        
        elif system == "Windows":
            result = subprocess.run(["query", "user"], capture_output=True, text=True, shell=True)
            if result.returncode == 0:
                print("Currently logged-in users:")
                print(result.stdout)
            else:
                print("No users logged in or error getting user list")
        
        else:
            print(f"Unsupported platform: {system}")
    
    except Exception as e:
        print(f"Error listing users: {e}")

if __name__ == "__main__":
    list_logged_users()

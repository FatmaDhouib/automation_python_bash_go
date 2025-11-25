#!/usr/bin/env python3
import subprocess
import sys

def restart_service(service_name="nginx"):
    """Restart a system service"""
    try:
        print(f"Restarting service: {service_name}")
        
        # Try systemctl first (Linux)
        result = subprocess.run(
            ["systemctl", "restart", service_name],
            capture_output=True,
            text=True
        )
        
        if result.returncode == 0:
            print(f"✓ Service {service_name} restarted successfully")
            return True
        else:
            print(f"✗ Failed to restart service: {result.stderr}")
            return False
    except FileNotFoundError:
        # Try service command (older Linux systems)
        try:
            result = subprocess.run(
                ["service", service_name, "restart"],
                capture_output=True,
                text=True
            )
            if result.returncode == 0:
                print(f"✓ Service {service_name} restarted successfully")
                return True
            else:
                print(f"✗ Failed to restart service: {result.stderr}")
                return False
        except Exception as e:
            print(f"✗ Error: {e}")
            print("Note: Requires root/sudo privileges")
            return False

if __name__ == "__main__":
    service = sys.argv[1] if len(sys.argv) > 1 else "nginx"
    restart_service(service)

#!/usr/bin/env python3
import zipfile
import os
import sys
from datetime import datetime

def backup_directory(source_dir="/etc", backup_path="/tmp/backup.zip"):
    """Create a ZIP archive of a directory"""
    if not os.path.exists(source_dir):
        print(f"Source directory {source_dir} does not exist")
        return False
    
    try:
        with zipfile.ZipFile(backup_path, 'w', zipfile.ZIP_DEFLATED) as zipf:
            for root, dirs, files in os.walk(source_dir):
                for file in files:
                    file_path = os.path.join(root, file)
                    arcname = os.path.relpath(file_path, os.path.dirname(source_dir))
                    try:
                        zipf.write(file_path, arcname)
                    except Exception as e:
                        print(f"Warning: Could not add {file_path}: {e}")
        
        print(f"Backup created successfully: {backup_path}")
        print(f"Size: {os.path.getsize(backup_path)} bytes")
        return True
    except Exception as e:
        print(f"Error creating backup: {e}")
        return False

if __name__ == "__main__":
    source = sys.argv[1] if len(sys.argv) > 1 else "/etc"
    backup = sys.argv[2] if len(sys.argv) > 2 else "/tmp/backup.zip"
    backup_directory(source, backup)

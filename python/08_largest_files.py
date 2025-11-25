#!/usr/bin/env python3
import os
import sys

def get_largest_files(directory=".", count=5):
    """List the N largest files in a directory"""
    try:
        files_with_sizes = []
        
        for entry in os.scandir(directory):
            if entry.is_file():
                try:
                    size = entry.stat().st_size
                    files_with_sizes.append((entry.path, size))
                except Exception as e:
                    print(f"Warning: Could not access {entry.path}: {e}")
        
        files_with_sizes.sort(key=lambda x: x[1], reverse=True)
        
        print(f"Top {count} largest files in {directory}:")
        print(f"{'Size':<15} {'File'}")
        print("-" * 60)
        
        for filepath, size in files_with_sizes[:count]:
            size_str = format_size(size)
            print(f"{size_str:<15} {os.path.basename(filepath)}")
    
    except Exception as e:
        print(f"Error: {e}")

def format_size(size):
    """Format size in human-readable format"""
    for unit in ['B', 'KB', 'MB', 'GB', 'TB']:
        if size < 1024.0:
            return f"{size:.2f} {unit}"
        size /= 1024.0
    return f"{size:.2f} PB"

if __name__ == "__main__":
    directory = sys.argv[1] if len(sys.argv) > 1 else "."
    count = int(sys.argv[2]) if len(sys.argv) > 2 else 5
    get_largest_files(directory, count)

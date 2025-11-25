#!/usr/bin/env python3
import urllib.request
import sys

def check_website(url="https://example.com"):
    """Check if a website is accessible (HTTP 200)"""
    try:
        response = urllib.request.urlopen(url, timeout=10)
        if response.getcode() == 200:
            print(f"✓ Website {url} is accessible (HTTP {response.getcode()})")
            return True
        else:
            print(f"✗ Website {url} returned HTTP {response.getcode()}")
            return False
    except urllib.error.HTTPError as e:
        print(f"✗ HTTP Error: {e.code} - {e.reason}")
        return False
    except urllib.error.URLError as e:
        print(f"✗ URL Error: {e.reason}")
        return False
    except Exception as e:
        print(f"✗ Error checking website: {e}")
        return False

if __name__ == "__main__":
    url = sys.argv[1] if len(sys.argv) > 1 else "https://example.com"
    check_website(url)

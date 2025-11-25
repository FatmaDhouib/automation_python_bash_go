#!/usr/bin/env python3
import smtplib
from email.mime.text import MIMEText
from email.mime.multipart import MIMEMultipart
import sys

def send_alert_email(to_email, subject, message, 
                     smtp_server="smtp.gmail.com", 
                     smtp_port=587,
                     from_email="your-email@gmail.com",
                     password="your-app-password"):
    """Send an alert email"""
    try:
        msg = MIMEMultipart()
        msg['From'] = from_email
        msg['To'] = to_email
        msg['Subject'] = subject
        
        msg.attach(MIMEText(message, 'plain'))
        
        server = smtplib.SMTP(smtp_server, smtp_port)
        server.starttls()
        server.login(from_email, password)
        
        server.send_message(msg)
        server.quit()
        
        print(f"✓ Email sent successfully to {to_email}")
        return True
    
    except Exception as e:
        print(f"✗ Error sending email: {e}")
        return False

if __name__ == "__main__":
    if len(sys.argv) < 4:
        print("Usage: python 07_send_email.py <to_email> <subject> <message>")
        print("\nNote: Configure SMTP settings in the script or use environment variables")
        sys.exit(1)
    
    to_email = sys.argv[1]
    subject = sys.argv[2]
    message = sys.argv[3]
    
    # For testing, you can use environment variables
    import os
    smtp_server = os.getenv("SMTP_SERVER", "smtp.gmail.com")
    smtp_port = int(os.getenv("SMTP_PORT", "587"))
    from_email = os.getenv("FROM_EMAIL", "your-email@gmail.com")
    password = os.getenv("EMAIL_PASSWORD", "your-app-password")
    
    send_alert_email(to_email, subject, message, smtp_server, smtp_port, from_email, password)

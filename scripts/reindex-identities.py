import urllib.request
import urllib.error
import json
import sys

# Kratos Admin API URL
ADMIN_URL = "http://127.0.0.1:4434"

def get_all_identities():
    identities = []
    page = 1
    per_page = 100
    
    while True:
        try:
            # Remove pagination params to match success of curl
            url = f"{ADMIN_URL}/admin/identities" 
            print(f"Fetching identities from {url}...")
            
            with urllib.request.urlopen(url) as response:
                if response.status != 200:
                   raise Exception(f"HTTP {response.status}")
                raw_data = response.read().decode('utf-8')
                # print(f"DEBUG: Raw response: {raw_data}") 
                data = json.loads(raw_data)
            
            if not data:
                print("  -> Got empty list.")
                break
            
            print(f"  -> Got {len(data)} identities.")
            identities.extend(data)
            
            if len(data) < per_page:
                break
                
            page += 1
        except Exception as e:
            print(f"Error fetching identities: {e}")
            sys.exit(1)
            
    return identities

def reindex_identity(identity):
    identity_id = identity['id']
    print(f"Re-indexing identity: {identity_id} ({identity.get('traits', {}).get('email', 'unknown')})")
    
    try:
        url = f"{ADMIN_URL}/admin/identities/{identity_id}"
        
        # Prepare body
        body = {
            "schema_id": identity['schema_id'],
            "traits": identity['traits'],
            "state": identity['state']
        }
        
        json_data = json.dumps(body).encode('utf-8')
        req = urllib.request.Request(url, data=json_data, method='PUT')
        req.add_header('Content-Type', 'application/json')
        
        with urllib.request.urlopen(req) as response:
             if response.status not in [200, 201]:
                 raise Exception(f"HTTP {response.status}")
        
        print("  -> Success")
    except Exception as e:
        print(f"  -> Failed: {e}")

if __name__ == "__main__":
    print(f"Starting re-indexing process against {ADMIN_URL}...")
    
    identities = get_all_identities()
    print(f"Found {len(identities)} identities.")
    
    for identity in identities:
        reindex_identity(identity)
        
    print("Re-indexing complete.")

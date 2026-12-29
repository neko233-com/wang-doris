#!/usr/bin/env python3
"""Independent synthetic direct-BE loopback fixture; no real Doris service or credentials."""
import json,os,pathlib,shutil,socket,subprocess,tempfile,threading,time
ROOT=pathlib.Path(__file__).resolve().parent.parent
BODY=b'{"id":1,"name":"\xe8\x8c\xb6"}\n'
CASES=("ok","pending","partial","fail","duplicate_label","wrong_label","overflow","redirect","truncate","overcap","timeout")
def take(conn,n):
    raw=bytearray()
    while len(raw)<n:
        chunk=conn.recv(n-len(raw))
        if not chunk: raise AssertionError("short request")
        raw.extend(chunk)
    return bytes(raw)
def peer(listener,mode,errors):
    try:
        conn,_=listener.accept()
        with conn:
            conn.settimeout(3);head=bytearray()
            while not head.endswith(b"\r\n\r\n"):
                assert len(head)<8192;head.extend(take(conn,1))
            request,*headers=head[:-4].decode("ascii").split("\r\n")
            assert request=="PUT /api/game/events/_stream_load HTTP/1.1"
            fields={}
            for line in headers:
                k,v=line.split(":",1);k=k.lower();assert k not in fields;fields[k]=v.strip()
            assert fields["host"]==f"127.0.0.1:{listener.getsockname()[1]}"
            assert {k:fields[k] for k in ("label","format","strict_mode","max_filter_ratio","timeout","read_json_by_line","content-type")}=={"label":"match-1","format":"json","strict_mode":"true","max_filter_ratio":"0","timeout":"3","read_json_by_line":"true","content-type":"application/json"}
            assert "authorization" not in fields and "expect" not in fields
            assert int(fields["content-length"])==len(BODY) and take(conn,len(BODY))==BODY
            if mode=="timeout":time.sleep(.2)
            elif mode=="redirect":conn.sendall(b"HTTP/1.1 307 Temporary Redirect\r\nLocation: http://127.0.0.1:9/other\r\nContent-Length: 0\r\n\r\n")
            else:
                row={"Status":"Success","Label":"match-1","TxnId":9007199254740993,"NumberTotalRows":1,"NumberLoadedRows":1,"NumberFilteredRows":0,"NumberUnselectedRows":0,"TwoPhaseCommit":"false"}
                if mode=="pending":row["Status"]="Publish Timeout"
                if mode=="partial":row["NumberLoadedRows"]=0;row["NumberFilteredRows"]=1
                if mode=="fail":row={"Status":"Fail","Label":"match-1"}
                if mode=="wrong_label":row["Label"]="unmatched"
                if mode=="overflow":row["TxnId"]=9223372036854775808
                if mode=="overcap":row["Message"]="x"*1024
                body=json.dumps(row,separators=(",",":")).encode()
                if mode=="duplicate_label":body=body[:-1]+b',"L\\u0061bel":"match-1"}'
                head=f"HTTP/1.1 200 OK\r\nContent-Type: application/json\r\nContent-Length: {len(body)}\r\n\r\n".encode()
                if mode=="truncate":conn.sendall(head+body[:3])
                elif mode=="overcap":conn.sendall(head+body)
                else:
                    conn.sendall(head+body[:7]);conn.sendall(body[7:])
        listener.settimeout(.08)
        try:extra,_=listener.accept();extra.close();raise AssertionError("unexpected retry")
        except TimeoutError:pass
    except BaseException as exc:errors.append(exc)
def main():
    compiler=os.environ.get("WANG_GATE_COMPILER","wang")
    with tempfile.TemporaryDirectory(prefix="wang-doris-peer-") as scratch:
        w=pathlib.Path(scratch);app=w/"app";app.mkdir();out=w/"native";out.mkdir()
        shutil.copytree(ROOT/"src",app/"src");(app/"integration").mkdir();shutil.copy2(ROOT/"integration/LocalPeer.wang",app/"integration/LocalPeer.wang")
        (app/"wang.toml").write_text((ROOT/"wang.toml").read_text().replace('entry = "src/Lib.wang"','entry = "integration/LocalPeer.wang"'));shutil.copy2(ROOT/"wang.lock",app/"wang.lock")
        subprocess.run([compiler,"check",str(app),"--ownership"],check=True,timeout=60)
        subprocess.run([compiler,"build-bin",str(app),"--no-plugins","-o",str(out)],check=True,timeout=60)
        native=out/("wang-doris.exe" if os.name=="nt" else "wang-doris")
        assert native.is_file()
        for lane in ("vm","native"):
            for mode in CASES:
                errors=[]
                with socket.socket() as listener:
                    listener.bind(("127.0.0.1",0));listener.listen(2);listener.settimeout(4)
                    endpoint=f"127.0.0.1:{listener.getsockname()[1]}";thread=threading.Thread(target=peer,args=(listener,mode,errors));thread.start()
                    cmd=[compiler,"run",str(app),"--",mode,endpoint] if lane=="vm" else [str(native),mode,endpoint]
                    result=subprocess.run(cmd,cwd=ROOT,capture_output=True,timeout=8);thread.join(5)
                    assert not thread.is_alive() and not errors,(lane,mode,errors)
                    assert result.returncode==0,(lane,mode,result.returncode,result.stderr.decode(errors="replace"))
                    print(lane,mode,"PASS")
if __name__=="__main__":main()

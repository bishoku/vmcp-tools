"""Measure real CLI stdout against synthetic catalogs. Requires optional tiktoken."""
import json
import os
from http.server import BaseHTTPRequestHandler, HTTPServer
from pathlib import Path
import subprocess
import sys
import tempfile
import threading

import tiktoken


def obj(**fields):
    return dict(type="object", properties=fields, required=list(fields))


def array(item):
    return dict(type="array", items=item)


string = dict(type="string")
number = dict(type="integer")
user = obj(uuid=string, display_name=string, account_id=string,
           links=obj(avatar=obj(href=string), html=obj(href=string)))
issue = obj(id=string, key=string, fields=obj(summary=string, assignee=user,
            reporter=user, labels=array(string), status=obj(name=string, id=string)))
samples = {
    "bitbucket": ("getRepository", obj(workspace=string, repo=string),
                  obj(uuid=string, name=string, owner=user, creator=user,
                      mainbranch=obj(name=string), reviewers=array(user)), "owner"),
    "jira": ("searchIssues", obj(jql=string, page=number),
             obj(total=number, issues=array(issue)), "issues[].fields.assignee"),
    "sonar": ("getMeasures", obj(component=string, metricKeys=string),
              obj(component=obj(key=string, name=string, measures=array(
                  obj(metric=string, value=string, periods=array(obj(index=number, value=string)))))),
              "component.measures[].value"),
}


class Catalog(BaseHTTPRequestHandler):
    def log_message(self, *args):
        pass

    def do_GET(self):
        slug = self.path.split("/")[4]
        name, inputs, output, _ = samples[slug]
        op = dict(name=name, method="GET", path="/"+name, enabled=True, readOnly=True,
                  parameters=[dict(name=k, schema=v, required=True, **{"in": "query"})
                              for k, v in inputs["properties"].items()], responseSchema=output)
        data = dict(slug=slug, kind="rest", enabled=True, rest=dict(operations=[op]))
        if self.path.endswith("/tools"):
            data = dict(items=[dict(name=name, inputSchema=inputs, outputSchema=obj(result=output))])
        self.send_response(200)
        self.end_headers()
        self.wfile.write(json.dumps(data).encode())


def main():
    enc = tiktoken.get_encoding("o200k_base")
    binary = str(Path(sys.argv[1]).resolve())
    with tempfile.TemporaryDirectory() as tmp, HTTPServer(("127.0.0.1", 0), Catalog) as server:
        threading.Thread(target=server.serve_forever, daemon=True).start()
        env = dict(os.environ, VMCP_CONFIG=tmp+"/config.json", VMCP_MANAGEMENT_TOKEN="fixture")

        def run(*args):
            return subprocess.check_output([binary, *args], env=env, text=True, cwd=tmp)

        run("config", "set-context", "fixture", "--server", f"http://127.0.0.1:{server.server_port}")
        print("fixture JSON YAML compact depth1 signature path")
        for slug, (name, _, _, path) in samples.items():
            base = ["upstream", "operation", slug, name]
            results = [run(*base, "-o", fmt) for fmt in ("json", "yaml", "compact")]
            results.extend([run(*base, "--depth", "1"),
                            run("upstream", "operations", slug, "--signatures"),
                            run(*base, "--output-path", "result."+path)])
            print(slug, *(len(enc.encode_ordinary(s)) for s in results))
            if "--show" in sys.argv:
                print(*results[2:], sep="\n")
        server.shutdown()


if __name__ == "__main__":
    main()

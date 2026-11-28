package main
import("net/http";"encoding/json";"os";"time";"regexp";"fmt";"bytes";"io";"log")
var pattern=regexp.MustCompile(`^https://github\.com/([A-Za-z0-9_.-]+)/([A-Za-z0-9_.-]+)/pull/([1-9][0-9]*)/?$`)
var client=&http.Client{Timeout:90*time.Second,CheckRedirect:func(r *http.Request,v []*http.Request)error{return http.ErrUseLastResponse}}
func reply(w http.ResponseWriter,status int,v any){w.Header().Set("Content-Type","application/json");w.WriteHeader(status);json.NewEncoder(w).Encode(v)}
func review(w http.ResponseWriter,r *http.Request){
var in struct{URL string `json:"url"`}
if json.NewDecoder(http.MaxBytesReader(w,r.Body,4096)).Decode(&in)!=nil {reply(w,400,map[string]string{"error":"invalid request"});return}
m:=pattern.FindStringSubmatch(in.URL);if m==nil||m[1]=="."||m[1]==".."||m[2]=="."||m[2]==".."{reply(w,400,map[string]string{"error":"invalid GitHub PR URL"});return}
req,_:=http.NewRequestWithContext(r.Context(),"GET",fmt.Sprintf("https://api.github.com/repos/%s/%s/pulls/%s",m[1],m[2],m[3]),nil)
req.Header.Set("Accept","application/vnd.github.diff");if t:=os.Getenv("GITHUB_TOKEN");t!=""{req.Header.Set("Authorization","Bearer "+t)}
res,e:=client.Do(req);if e!=nil{reply(w,502,map[string]string{"error":"GitHub unavailable"});return};defer res.Body.Close()
if res.StatusCode!=200{reply(w,502,map[string]string{"error":fmt.Sprintf("GitHub returned %d",res.StatusCode)});return}
diff,e:=io.ReadAll(io.LimitReader(res.Body,200001));if e!=nil||len(diff)>200000{reply(w,422,map[string]string{"error":"diff exceeds limit or cannot be read"});return}
payload,_:=json.Marshal(map[string]string{"diff":string(diff)})
url:=os.Getenv("REVIEW_SERVICE_URL");if url==""{url="http://localhost:8000"}
rr,e:=http.NewRequestWithContext(r.Context(),"POST",url+"/review",bytes.NewReader(payload));if e!=nil{reply(w,500,map[string]string{"error":"invalid reviewer configuration"});return};rr.Header.Set("Content-Type","application/json")
out,e:=client.Do(rr);if e!=nil{reply(w,502,map[string]string{"error":"reviewer unavailable"});return};defer out.Body.Close()
body,e:=io.ReadAll(io.LimitReader(out.Body,1000001));if e!=nil||len(body)>1000000||!json.Valid(body){reply(w,502,map[string]string{"error":"invalid reviewer response"});return}
w.Header().Set("Content-Type","application/json");w.WriteHeader(out.StatusCode);w.Write(body)
}
func main(){mux:=http.NewServeMux();mux.HandleFunc("GET /healthz",func(w http.ResponseWriter,r *http.Request){reply(w,200,map[string]string{"status":"ok"})});mux.HandleFunc("POST /v1/reviews",review);log.Fatal((&http.Server{Addr:":8080",Handler:mux,ReadHeaderTimeout:5*time.Second}).ListenAndServe())}

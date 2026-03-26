using System;
using System.Net.Http;
using System.Threading.Tasks;
using System.Windows.Forms;

namespace DarkNexusClient
{
    public partial class MainForm : Form
    {
        private string apiToken;
        private HttpClient client = new HttpClient();

        public MainForm()
        {
            InitializeComponent();
            this.Load += OnLoad;
        }

        private async void OnLoad(object sender, EventArgs e)
        {
            var wallet = "YOUR_XMR_ADDRESS"; // read from settings
            var login = await client.PostAsync("http://panel.onion/api/login", 
                new FormUrlEncodedContent(new[] { new KeyValuePair<string,string>("wallet", wallet) }));
            var json = await login.Content.ReadAsStringAsync();
            dynamic tokenObj = Newtonsoft.Json.JsonConvert.DeserializeObject(json);
            apiToken = tokenObj.token;
        }

        private async void btnConnect_Click(object sender, EventArgs e)
        {
            client.DefaultRequestHeaders.Add("Authorization", "Bearer " + apiToken);
            var resp = await client.PostAsync("http://panel.onion/api/vpn/user", null);
            var config = await resp.Content.ReadAsStringAsync();
            System.IO.File.WriteAllText(@"C:\ProgramData\WireGuard\darknexus.conf", config);
            System.Diagnostics.Process.Start("wireguard", "/installtunnelservice darknexus.conf");
            System.Diagnostics.Process.Start("net", "start wgdarknexus");
        }
    }
}

using System;
using System.IO;
using System.IO.Compression;
using System.Diagnostics;
using System.Reflection;
using System.Windows.Forms;

internal static class SetupLauncher {
 [STAThread] static int Main(string[] args) {
  string dir=Path.Combine(Path.GetTempPath(),"AdShhSetup-"+Guid.NewGuid().ToString("N"));
  try {
   Directory.CreateDirectory(dir);
   using(Stream payload=Assembly.GetExecutingAssembly().GetManifestResourceStream("AdShh.Payload"))
   using(ZipArchive zip=new ZipArchive(payload,ZipArchiveMode.Read)) {
    string root=Path.GetFullPath(dir)+Path.DirectorySeparatorChar;
    foreach(ZipArchiveEntry entry in zip.Entries) {
     string target=Path.GetFullPath(Path.Combine(dir,entry.FullName));
     if(!target.StartsWith(root,StringComparison.OrdinalIgnoreCase)) throw new InvalidDataException("Invalid package path.");
     if(String.IsNullOrEmpty(entry.Name)){Directory.CreateDirectory(target);continue;}
     Directory.CreateDirectory(Path.GetDirectoryName(target));
     using(Stream input=entry.Open()) using(FileStream output=File.Open(target,FileMode.CreateNew,FileAccess.Write)){input.CopyTo(output);}
    }
   }
   string ps=Path.Combine(Environment.GetFolderPath(Environment.SpecialFolder.System),"WindowsPowerShell","v1.0","powershell.exe");
   string setup=Path.Combine(dir,"Setup.ps1");
   bool smoke=Array.IndexOf(args,"--smoke-test")>=0;
   string locale=Array.IndexOf(args,"--lang=en")>=0?" -Language en":Array.IndexOf(args,"--lang=ru")>=0?" -Language ru":"";
   var info=new ProcessStartInfo(ps,"-NoProfile -STA -ExecutionPolicy Bypass -WindowStyle Hidden -File \""+setup+"\""+(smoke?" -SmokeTest":"")+locale);
   info.UseShellExecute=false; info.CreateNoWindow=true; info.WorkingDirectory=dir;
   using(Process process=Process.Start(info)){process.WaitForExit();return process.ExitCode;}
  }catch(Exception e){MessageBox.Show(e.Message,"AdShh Setup",MessageBoxButtons.OK,MessageBoxIcon.Error);return 1;}
  finally{try{Directory.Delete(dir,true);}catch{}}
 }
}

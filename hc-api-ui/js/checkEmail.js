/*document.addEventListener("DOMContentLoaded", () => {
  const form = document.getElementById("emailForm");
  const responseMsg = document.getElementById("responseMsg");

  form.addEventListener("submit", async (e) => {
    e.preventDefault();
    const formData = new FormData(form);
    const email = formData.get("email");

    try {
      const res = await fetch("http://localhost:8000/api/user/checkEmail", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ email }),
      });

      const result = await res.json();
      if (res.ok) {
         if ( result.payload.isExist) {
              // window.location.href = `login.html?email=${encodeURIComponent(email)}`;
              localStorage.setItem("email", email);
               window.location.href="login.html"
         } else {
          // Trigger OTP send and redirect to verify page
          const sendOtpRes = await fetch("http://localhost:8000/api/user/sendOtp", {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ email }),
          });

          if (sendOtpRes.ok) {

            window.location.href = `verify.html?email=${encodeURIComponent(email)}&message=${encodeURIComponent("OTP sent to your email. Please check.")}`;
          } else {
            responseMsg.innerText = " Failed to send OTP.";
          }
        }
      } else {
        responseMsg.innerText = ` ${result.error || "Email check failed"}`;
      }
    } catch (err) {
      responseMsg.innerText = " Something went wrong.";
    }
  });
});
*/


document.addEventListener("DOMContentLoaded", () => {
  const form = document.getElementById("emailForm");
  const responseMsg = document.getElementById("responseMsg");

  form.addEventListener("submit", async (e) => {
    e.preventDefault();
    const formData = new FormData(form);
    const email = formData.get("email");

    try {
      // 🔍 Step 1: Check if email exists
      const res = await fetch("http://localhost:8000/api/user/checkEmail", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ email }),
      });

      const result = await res.json();

      if (res.ok) {
        if (result.payload?.isExist) {
          // ✅ Email exists — redirect to login
          localStorage.setItem("email", email);
          window.location.href = "login.html";
        } else {
          // ✉️ Email doesn't exist — send OTP
          const sendOtpRes = await fetch("http://localhost:8000/api/user/sendOtp", {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ email }),
          });

          if (sendOtpRes.ok) {
            window.location.href = `verify.html?email=${encodeURIComponent(email)}&message=${encodeURIComponent("OTP sent to your email. Please check.")}`;
          } else {
            const sendOtpErr = await sendOtpRes.json();
            responseMsg.innerText = sendOtpErr?.responseCodes?.[0]?.message || " Failed to send OTP.";
            responseMsg.style.color = "red";
          }
        }
      } else {
        const errResult = result;
        responseMsg.innerText = errResult?.responseCodes?.[0]?.message || " Email check failed.";
        responseMsg.style.color = "red";
      }
    } catch (err) {
      responseMsg.innerText = " Something went wrong. Please try again.";
      responseMsg.style.color = "red";
    }
  });
});

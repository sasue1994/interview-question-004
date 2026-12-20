import { CommonModule } from '@angular/common';
import { Component, signal } from '@angular/core';
import { FormControl, FormGroup, ReactiveFormsModule, Validators } from '@angular/forms';
import { RegisterService } from '../../services/register-service';
@Component({
  imports: [ReactiveFormsModule,CommonModule],
  selector: 'app-register-from',
  styleUrl: './register-from.css',
  templateUrl: './register-from.html',
})


export class RegisterFrom {

  constructor(private registerService: RegisterService) {}

  alertMessage = signal('');
  alertType = signal<'success' | 'error'>('success');

  registerForm = new FormGroup({
    fName:  new FormControl(''),
    lName:  new FormControl(''),
    email: new FormControl('', [
    Validators.required,
    Validators.email
  ]),
    phoneNo:  new FormControl('', [
    Validators.required,
    Validators.pattern(/^0[0-9]{9}$/)
  ]),
    profileBase64: new FormControl(''),
    birthDate:  new FormControl('', [
    Validators.required
  ]),
    occuptionId:  new FormControl('', [
    Validators.required
  ]),
    genderId:  new FormControl(''),
    fileRaw:  new FormControl('', [
    Validators.required
  ]),
  });

  onSave(event: Event) {
    console.log("save")
    event.preventDefault();


    if (this.registerForm.invalid) {
      this.registerForm.markAllAsTouched();
      return;
    }

    console.log(this.registerForm.value);

    const data = this.registerForm.value;

    this.registerService.save(data).subscribe({
      next: (res) => {
        console.log('saved ==> ', res);
        this.showAlert(`save data success id : ${res.id}`);
        this.onClear();
      },
      error: (err) => {
        console.error(err);
        this.showAlert(`save data failed  : ${err.error.error}`, 'error');
      },
    });



    
  }

  onClear(){
      this.registerForm.reset({
        fName: '',
        lName: '',
        email: '',
        phoneNo: '',
        profileBase64: '',
        birthDate: '',
        occuptionId: '',
        genderId: '',
        fileRaw: ''
     });
  }


    onProfileChange(e: Event) {
        const input = e.target as HTMLInputElement;
        const file = input.files?.[0];

        if (!file) {
           console.log('No file');
           return;
        }

    console.log('file name ==> ', file.name);

    const reader = new FileReader();

      reader.onload = () => {
          if (typeof reader.result !== 'string') {
            console.log('error');
            return;
          }

          const base64 = reader.result.split(',')[1];

          this.registerForm.patchValue({
              profileBase64: base64
          });

          console.log('Base64  ==> ', base64);
    };

    reader.readAsDataURL(file);

    }

    showAlert(message: string, type: 'success' | 'error' = 'success') {
      this.alertMessage.set(message);
      this.alertType.set(type);
      setTimeout(() => this.alertMessage.set(''), 3000);
    }

}

